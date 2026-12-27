#!/usr/bin/env python3
"""Build and query the development capability database using Python's standard library."""

import argparse
import backlog
import collections
from contextlib import closing
import fnmatch
import hashlib
import io
import json
import os
from pathlib import Path
import re
import sqlite3
import subprocess
import tarfile
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
DATABASE = HERE / "capabilities.sqlite"
REFERENCE = ROOT / "references/alphaTab"
STATUSES = ("supported", "partial", "missing", "unverified", "out-of-scope")
UPSTREAM_DISPOSITIONS = ("authored", "derived", "excluded")


def read_json(path):
    return json.loads(path.read_text())


def read_upstream_ownership():
    overlay = os.environ.get("UPSTREAM_OWNERSHIP_OVERLAY")
    return read_json(Path(overlay) if overlay else HERE / "upstream-ownership.json")


def packed(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False)


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def input_hashes():
    paths = sorted(ROOT.glob("*.go")) + sorted((ROOT / "integration").glob("*.go"))
    paths += [ROOT / "go.mod", ROOT / "go.sum", ROOT / "docs/semantic-model.md", ROOT / "styles/legacy.gpss"]
    paths += [ROOT / "conformance" / name for name in (
        "oracle.json", "feature-ledger.json", "upstream-inventory.json",
        "fixture-inventory.json", "corpus-snapshot.json", "oracle.mjs")]
    paths.append(HERE / "upstream-ownership.json")
    return {str(p.relative_to(ROOT)): sha(p) for p in paths if p.exists()}


def upstream_fixtures():
    oracle = read_json(ROOT / "conformance/oracle.json")
    matches = collections.defaultdict(list)
    for fixture in read_json(ROOT / "conformance/fixture-inventory.json")["fixtures"]:
        data = (ROOT / fixture["path"]).read_bytes()
        blob = hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()
        matches[blob].append(fixture["path"])
    listing = subprocess.check_output(["git", "-C", str(REFERENCE), "ls-tree", "-r", oracle["sourceRevision"], "packages/alphatab/test-data"], text=True)
    result = []
    for line in listing.splitlines():
        info, path = line.split("\t", 1)
        if not re.match(r"packages/alphatab/test-data/guitarpro[3-8]/.*\.(gp|gpx|gp3|gp4|gp5)$", path):
            continue
        blob = info.split()[2]
        result.append({"path": path, "blob_sha1": blob, "local_matches": matches.get(blob, [])})
    return result


def discover():
    """Lexical discovery for pinned TS style; uncertain symbols remain unverified.

    Unlike the old scanner, preserve the declaring class, including multiple
    classes in one file. Include every enum member, not just the primary model.
    This is a source inventory, not a TypeScript type checker or behavior proof.
    """
    oracle = read_json(ROOT / "conformance/oracle.json")
    legacy = {x["name"]: x["disposition"] for x in
              read_json(ROOT / "conformance/upstream-inventory.json")["modelSymbols"]}
    folders = [f"packages/alphatab/src/{folder}" for folder in ("model", "importer", "exporter", "midi")]
    folders.append("packages/alphatab/test/importer")
    archive = subprocess.check_output(["git", "-C", str(REFERENCE), "archive", oracle["sourceRevision"], *folders])
    files = {}
    with tarfile.open(fileobj=io.BytesIO(archive)) as tar:
        for entry in tar:
            if not entry.isfile() or not entry.name.endswith(".ts"):
                continue
            if "/test/" in entry.name and not Path(entry.name).name.startswith("Gp"):
                continue
            files[entry.name] = tar.extractfile(entry).read()
    return discover_files(files, legacy)


def discover_files(files, legacy=None):
    """Discover declarations, dispatches, and explicit property assignments."""
    legacy = legacy or {}
    constructs, sources = [], {}
    for relative, content in sorted(files.items()):
        sources[relative] = hashlib.sha256(content).hexdigest()
        owner, owner_kind, method = Path(relative).stem, "", ""
        local_types = {}
        counts = collections.Counter()
        in_comment = False
        for number, original in enumerate(content.decode().splitlines(), 1):
            line = original
            # Pinned declarations are line-oriented. Ignore comments and examples.
            if in_comment:
                if "*/" not in line:
                    continue
                line = line.split("*/", 1)[1]
                in_comment = False
            while "/*" in line:
                before, after = line.split("/*", 1)
                if "*/" in after:
                    line = before + after.split("*/", 1)[1]
                else:
                    line, in_comment = before, True
                    break
            if line.lstrip().startswith("//"):
                continue
            declaration = re.match(r"^(?:export )?(?:abstract )?(class|enum|interface) (\w+)", line)
            found = []
            if declaration:
                owner_kind, owner = declaration.groups()
                method = ""
                local_types = {}
                found.append((owner_kind, owner))
            member = re.match(r"^    public\s+(?:(?:static|readonly|override|abstract|async)\s+)*(?:(get|set)\s+)?([\w$]+)(.*)", line)
            if member:
                accessor, name, tail = member.groups()
                kind = accessor or ("method" if tail.lstrip().startswith(("(", "<")) else "field")
                if name != "constructor":
                    found.append((kind, f"{owner}.{name}"))
            if owner_kind in ("enum", "interface"):
                member = re.match(r"^    ([\w$]+)\s*(?:[=,}:?(]|$)", line)
                if member:
                    found.append(("enum-member" if owner_kind == "enum" else "interface-member",
                                  f"{owner}.{member[1]}"))
            func = re.match(r"^    (?:private|public|protected)\s+(?:(?:static|async|override)\s+)*(\w+)\s*[(<]", line)
            if func:
                method = func[1]
                local_types = {}
            local = re.match(
                r"^\s*(?:const|let|var)\s+([_$A-Za-z][_$A-Za-z0-9]*)"
                r"(?:\s*:\s*([_$A-Za-z][_$A-Za-z0-9]*))?"
                r"(?:\s*=\s*new\s+([_$A-Za-z][_$A-Za-z0-9]*))?",
                line,
            )
            if local and (local[2] or local[3]):
                local_types[local[1]] = local[2] or local[3]
            case = re.match(r"\s*case\s+(.+?):\s*(?://.*)?$", line)
            if case:
                found.append(("dispatch", f"{owner}.{method}:{case[1].strip(chr(39) + chr(34))}"))
            assignment = re.match(
                r"^\s*((?:this\.)?[_$A-Za-z][_$A-Za-z0-9]*(?:\[[^\]]+\])?"
                r"(?:\??\.[_$A-Za-z][_$A-Za-z0-9]*(?:\[[^\]]+\])?)+)"
                r"\s*(?:\?\?=|\|\|=|&&=|[+\-*/]?=(?!=|>))",
                line,
            )
            if assignment:
                found.append(("assignment", f"{owner}.{method}:{assignment[1]}"))
            for kind, name in found:
                key = f"{relative}::{kind}::{name}"
                counts[key] += 1
                item = {"id": f"{key}::{counts[key]}", "path": relative,
                        "line": number, "kind": kind, "name": name,
                        "declaration": original.strip(),
                        "legacy_disposition": legacy.get(name)}
                if kind == "assignment":
                    root = assignment[1].replace("?.", ".").split(".", 1)[0]
                    item["assignment_root_type"] = local_types.get(root)
                constructs.append(item)
    return sources, constructs


def validate_catalog(catalog, constructs):
    ids = set()
    go_sources = "\n".join(p.read_text() for p in ROOT.rglob("*_test.go") if "references" not in p.parts)
    fields = {f"{t['type']}.{f}" for t in read_json(ROOT / "conformance/feature-ledger.json")["semanticContracts"]["modelTypes"] for f in t["fields"]}
    for cap in catalog["capabilities"]:
        if cap["id"] in ids:
            raise ValueError(f"Duplicate capability {cap['id']}")
        ids.add(cap["id"])
        if set(cap["stages"]) != {"import", "model", "export"} or any(s not in STATUSES for s in cap["stages"].values()):
            raise ValueError(f"Invalid stages: {cap['id']}")
        if not cap["finding"] or not cap["acceptance"] or not cap["evidence"]:
            raise ValueError(f"Missing review evidence: {cap['id']}")
        for pattern in cap.get("upstream", []):
            if not any(fnmatch.fnmatchcase(c["name"], pattern) for c in constructs):
                raise ValueError(f"Unmatched upstream selector {cap['id']}: {pattern}")
        for item in cap["evidence"]:
            if item["kind"] == "source" and not (ROOT / item["reference"].split(":")[0]).is_file():
                raise ValueError(f"Missing source: {item}")
            if item["kind"] == "test" and not re.search(r"func\s+" + re.escape(item["reference"]) + r"\(", go_sources):
                raise ValueError(f"Missing test: {item}")
            if item["kind"] == "field" and item["reference"] not in fields:
                raise ValueError(f"Missing public field: {item}")


def match_source_policy(policies, path):
    for policy in policies:
        if fnmatch.fnmatchcase(path, policy["pattern"]):
            return policy
    raise ValueError(f"Upstream source has no scope policy: {path}")


def unique_exact_catalog_owners(catalog):
    """Return the sole capability naming each non-wildcard upstream declaration."""
    owners = collections.defaultdict(set)
    for capability in catalog["capabilities"]:
        for selector in capability.get("upstream", []):
            if not any(char in selector for char in "*?[]"):
                owners[selector].add(capability["id"])
    return {declaration: next(iter(capabilities))
            for declaration, capabilities in owners.items() if len(capabilities) == 1}


def infer_assignment_model_declaration(construct, declarations):
    """Resolve simple model assignment paths without trusting review metadata.

    The pinned importers use stable model-shaped variable names (``score``,
    ``staff``, ``newBeat``) and public model fields. Following that path through
    declared field types gives an independent completeness check for direct and
    nested assignments such as ``score.stylesheet.barNumberDisplay``.
    """
    if construct["kind"] != "assignment":
        return None
    lhs = construct["name"].split(":", 1)[1].replace("?.", ".")
    segments = [re.sub(r"\[.*", "", part) for part in lhs.split(".")]
    if segments and segments[0] == "this":
        segments = segments[1:]
    if len(segments) < 2:
        return None

    classes = {name.split(".", 1)[0] for name in declarations}
    classes_by_lower = collections.defaultdict(list)
    for class_name in classes:
        classes_by_lower[class_name.lower()].append(class_name)
    root = segments.pop(0).lstrip("_")
    root_candidates = [construct.get("assignment_root_type"), root]
    if root.startswith("new") and len(root) > 3:
        root_candidates.append(root[3:])
    current_class = None
    for candidate in root_candidates:
        if not candidate:
            continue
        matches = classes_by_lower[candidate.lower()]
        if len(matches) == 1:
            current_class = matches[0]
            break
    if current_class is None:
        return None

    for index, member in enumerate(segments):
        declaration_name = f"{current_class}.{member}"
        declaration = declarations.get(declaration_name)
        if declaration is None:
            return None
        if index == len(segments) - 1:
            return declaration_name
        field_type = re.search(
            rf"\b{re.escape(member)}\??\s*:\s*(?:ReadonlyArray<|Array<)?([A-Z][_$A-Za-z0-9]*)",
            declaration["declaration"],
        )
        if field_type is None:
            return None
        current_class = field_type.group(1)
    return None


def validate_upstream_ownership(ownership, sources, constructs, capability_ids, baseline_constructs=6656, expected_removals=224,
                                exact_catalog_owners=None):
    oracle = read_json(ROOT / "conformance/oracle.json")
    if ownership.get("source_revision") != oracle["sourceRevision"]:
        raise ValueError("Upstream ownership source revision does not match the pinned oracle")
    policies = ownership.get("path_policies", [])
    if not policies:
        raise ValueError("Upstream ownership has no source path policies")
    for policy in policies:
        if not policy.get("pattern") or not policy.get("source_scope") or not policy.get("reason"):
            raise ValueError(f"Incomplete upstream path policy: {policy}")
        if not isinstance(policy.get("formats"), list) or not isinstance(policy.get("review_kinds"), list):
            raise ValueError(f"Incomplete upstream applicability: {policy['pattern']}")
        if (not any(fnmatch.fnmatchcase(path, policy["pattern"]) for path in sources)
                and (policy["review_kinds"] or not policy["source_scope"].startswith("excluded-"))):
            raise ValueError(f"Stale unmatched upstream path policy: {policy['pattern']}")

    by_id = {construct["id"]: construct for construct in constructs}
    reviews = ownership.get("construct_reviews", [])
    review_by_id = {}
    for review in reviews:
        construct_id = review.get("construct_id")
        if construct_id in review_by_id:
            raise ValueError(f"Duplicate upstream construct review: {construct_id}")
        construct = by_id.get(construct_id)
        if construct is None:
            raise ValueError(f"Stale unmatched upstream construct review: {construct_id}")
        policy = match_source_policy(policies, construct["path"])
        if review.get("source_scope") != policy["source_scope"] or review.get("formats") != policy["formats"]:
            raise ValueError(f"Upstream review has incorrect source applicability: {construct_id}")
        disposition = review.get("disposition")
        if disposition not in UPSTREAM_DISPOSITIONS or not review.get("reason"):
            raise ValueError(f"Upstream review has no disposition or reason: {construct_id}")
        primary = review.get("primary_capability")
        secondary = review.get("secondary_capabilities", [])
        if disposition == "authored" and not primary:
            raise ValueError(f"Authored upstream construct has no primary capability owner: {construct_id}")
        if primary:
            if any(char in primary for char in "*?[]"):
                raise ValueError(f"Wildcard-only authored ownership is forbidden: {construct_id}")
            if primary == "upstream-discovery":
                raise ValueError(f"Audit capability cannot own authored Guitar Pro syntax: {construct_id}")
            if primary not in capability_ids:
                raise ValueError(f"Unknown primary capability owner {primary}: {construct_id}")
        if not isinstance(secondary, list) or len(secondary) != len(set(secondary)) or primary in secondary:
            raise ValueError(f"Invalid secondary capability associations: {construct_id}")
        if any(owner not in capability_ids or any(char in owner for char in "*?[]") for owner in secondary):
            raise ValueError(f"Unknown secondary capability association: {construct_id}")
        model = review.get("model_declaration")
        if model:
            matches = [candidate for candidate in constructs
                       if candidate["name"] == model and candidate["kind"] in ("field", "set", "enum-member")
                       and "/model/" in candidate["path"]]
            if not matches:
                raise ValueError(f"Upstream review links an unknown model declaration {model}: {construct_id}")
        review_by_id[construct_id] = review

    required = {construct["id"] for construct in constructs
                if construct["kind"] in match_source_policy(policies, construct["path"])["review_kinds"]}
    missing = sorted(required - review_by_id.keys())
    if missing:
        raise ValueError(f"In-scope upstream dispatch or assignment has no review: {missing[0]}")
    extra = sorted(review_by_id.keys() - required)
    if extra:
        raise ValueError(f"Upstream review is outside its path policy: {extra[0]}")

    declarations = {construct["name"]: construct for construct in constructs
                    if construct["kind"] in ("field", "set", "enum-member") and "/model/" in construct["path"]}
    expected_model = set()
    for construct_id, review in review_by_id.items():
        if review["disposition"] != "authored":
            continue
        inferred = infer_assignment_model_declaration(by_id[construct_id], declarations)
        if inferred:
            expected_model.add(inferred)
            linked = review.get("model_declaration")
            if not linked:
                raise ValueError(
                    f"Independently inferred authored assignment has no model declaration link "
                    f"{inferred}: {construct_id}")
            if linked != inferred:
                raise ValueError(
                    f"Importer assignment links the wrong model declaration {linked}, want {inferred}: {construct_id}")
        # The link is reviewed association metadata, not completeness evidence.
        # Required declarations come only from independently resolved assignment
        # paths and explicit Class.member references in the pinned source line.
        for owner, member in re.findall(
                r"\b([A-Z][_$A-Za-z0-9]*)\.([_$A-Za-z][_$A-Za-z0-9]*)\b",
                by_id[construct_id]["declaration"]):
            declaration = f"{owner}.{member}"
            if declaration in declarations:
                expected_model.add(declaration)
    model_reviews = {}
    for review in ownership.get("model_reviews", []):
        declaration = review.get("declaration")
        if declaration in model_reviews:
            raise ValueError(f"Duplicate importer-populated model review: {declaration}")
        if declaration not in declarations:
            raise ValueError(f"Stale unmatched importer-populated model review: {declaration}")
        if review.get("disposition") != "authored" or not review.get("reason"):
            raise ValueError(f"Importer-populated public field or enum has no disposition: {declaration}")
        primary = review.get("primary_capability")
        secondary = review.get("secondary_capabilities", [])
        if not primary:
            raise ValueError(f"Importer-populated public field or enum has no owner: {declaration}")
        if primary == "upstream-discovery" or primary not in capability_ids or any(char in primary for char in "*?[]"):
            raise ValueError(f"Invalid importer-populated model owner {primary}: {declaration}")
        if (not isinstance(secondary, list) or primary in secondary or len(secondary) != len(set(secondary))
                or any(owner not in capability_ids or any(char in owner for char in "*?[]") for owner in secondary)):
            raise ValueError(f"Invalid model secondary capability associations: {declaration}")
        formats = review.get("formats")
        if not isinstance(formats, list) or not formats or any(fmt not in ("gp3", "gp4", "gp5", "gp6", "gp7", "gp8") for fmt in formats):
            raise ValueError(f"Importer-populated model declaration has no source applicability: {declaration}")
        model_reviews[declaration] = review
    missing_model = sorted(expected_model - model_reviews.keys())
    if missing_model:
        raise ValueError(f"Importer-populated public field or enum has no review: {missing_model[0]}")
    stale_model = sorted(model_reviews.keys() - expected_model)
    if stale_model:
        raise ValueError(f"Model review is not linked from importer syntax: {stale_model[0]}")

    if exact_catalog_owners is None:
        exact_catalog_owners = unique_exact_catalog_owners(read_json(HERE / "catalog.json"))
    ambiguity_by_declaration = {}
    for ambiguity in ownership.get("catalog_owner_ambiguities", []):
        declaration = ambiguity.get("declaration")
        if declaration in ambiguity_by_declaration:
            raise ValueError(f"Duplicate catalog owner ambiguity: {declaration}")
        expected = exact_catalog_owners.get(declaration)
        allowed = ambiguity.get("allowed_primary_capabilities", [])
        if (declaration not in model_reviews or ambiguity.get("catalog_capability") != expected
                or not ambiguity.get("reason") or len(allowed) < 2 or len(allowed) != len(set(allowed))
                or expected not in allowed or any(owner not in capability_ids for owner in allowed)):
            raise ValueError(f"Invalid catalog owner ambiguity: {declaration}")
        model = model_reviews[declaration]
        if model["primary_capability"] not in allowed or expected not in {
                model["primary_capability"], *model.get("secondary_capabilities", [])}:
            raise ValueError(f"Catalog owner ambiguity is not represented: {declaration}")
        ambiguity_by_declaration[declaration] = ambiguity

    for declaration, expected in exact_catalog_owners.items():
        model = model_reviews.get(declaration)
        if model is None:
            continue
        ambiguity = ambiguity_by_declaration.get(declaration)
        if ambiguity:
            allowed = set(ambiguity["allowed_primary_capabilities"])
            linked = [review for review in review_by_id.values()
                      if review["disposition"] == "authored"
                      and review.get("model_declaration") == declaration]
            if any(review["primary_capability"] not in allowed for review in linked):
                raise ValueError(f"Linked construct is outside catalog owner ambiguity: {declaration}")
            continue
        if model["primary_capability"] != expected:
            raise ValueError(
                f"Unique exact catalog owner mismatch for {declaration}: "
                f"{model['primary_capability']}, want {expected}")
        linked = [review for review in review_by_id.values()
                  if review["disposition"] == "authored"
                  and review.get("model_declaration") == declaration]
        mismatch = next((review for review in linked if review["primary_capability"] != expected), None)
        if mismatch:
            raise ValueError(
                f"Linked construct disagrees with unique exact catalog owner {expected}: "
                f"{mismatch['construct_id']}")
    for construct_id, review in review_by_id.items():
        declaration = review.get("model_declaration")
        if review["disposition"] != "authored" or not declaration:
            continue
        owners = {review["primary_capability"], *review.get("secondary_capabilities", [])}
        if model_reviews[declaration]["primary_capability"] not in owners:
            raise ValueError(f"Importer assignment owner disagrees with linked model declaration: {construct_id}")

    migration = ownership.get("migration", {})
    previous = migration.get("previous_constructs")
    retained = migration.get("retained_constructs")
    added = migration.get("added_constructs")
    removed = migration.get("removed_constructs")
    if (previous != baseline_constructs or retained != previous - expected_removals
            or removed != expected_removals or added != len(constructs) - retained
            or migration.get("current_constructs") != len(constructs)
            or migration.get("unexplained_removals") != []
            or migration.get("source_files") != len(sources)
            or migration.get("reviewed_gp_constructs") != len(required)
            or migration.get("reviewed_model_declarations") != len(model_reviews)):
        raise ValueError("Upstream construct migration summary is incomplete or stale")
    return review_by_id, model_reviews, {path: match_source_policy(policies, path) for path in sources}


def validate_support_claims(catalog, ledger):
    supported = {(cap["id"], stage) for cap in catalog["capabilities"]
                 for stage, status in cap["stages"].items() if status == "supported"}
    claims = [(claim["capability"], claim["stage"])
              for claim in ledger["semanticMatrix"].get("capabilityClaims", [])]
    duplicates = [key for key, count in collections.Counter(claims).items() if count != 1]
    if duplicates:
        raise ValueError(f"Duplicate support claims: {duplicates}")
    extra = sorted(set(claims) - supported)
    if extra:
        raise ValueError(f"Support claim for non-supported stage: {extra}")
    missing = sorted(supported - set(claims))
    if missing:
        raise ValueError(f"Supported stage without executable claim: {missing}")


def build(path):
    catalog = read_json(HERE / "catalog.json")
    sources, constructs = discover()
    validate_catalog(catalog, constructs)
    ownership = read_upstream_ownership()
    reviews, model_reviews, source_policies = validate_upstream_ownership(
        ownership, sources, constructs, {capability["id"] for capability in catalog["capabilities"]},
        exact_catalog_owners=unique_exact_catalog_owners(catalog))
    ledger = read_json(ROOT / "conformance/feature-ledger.json")
    validate_support_claims(catalog, ledger)
    con = sqlite3.connect(path)
    con.executescript((HERE / "schema.sql").read_text())
    oracle = read_json(ROOT / "conformance/oracle.json")
    metadata = {"schema_version": "2", "oracle": packed(oracle),
                "reviewed_at": catalog["reviewed_at"], "reviewed_commit": catalog["reviewed_commit"],
                "input_hashes": packed(input_hashes()),
                "scope": "GP3-GP8 import, public authored model, GP8 export; excluded capabilities listed separately",
                "status_basis": "Source review and linked scoped tests. A supported row does not prove all variants.",
                "discovery_limit": "Lexical pinned-source declarations, case labels, and explicit property assignments; applicability is conservative at importer/configuration-file level, not an exact branch-by-version proof."}
    con.executemany("INSERT INTO metadata VALUES (?,?)", metadata.items())
    con.executemany("INSERT INTO source_file VALUES (?,?)", sources.items())
    for item in constructs:
        policy = source_policies[item["path"]]
        con.execute("INSERT INTO upstream_construct(id,path,line,kind,name,declaration,legacy_disposition,source_scope,source_formats,scope_reason) VALUES (:id,:path,:line,:kind,:name,:declaration,:legacy_disposition,:source_scope,:source_formats,:scope_reason)", {
            **item, "source_scope": policy["source_scope"], "source_formats": packed(policy["formats"]),
            "scope_reason": policy["reason"]})
    for cap in catalog["capabilities"]:
        con.execute("INSERT INTO capability VALUES (?,?,?,?,?,?,?,?)", (
            cap["id"], cap["domain"], cap["title"], cap["scope"], cap["priority"],
            packed(cap["formats"]), cap["finding"], cap["acceptance"]))
        con.executemany("INSERT INTO assessment VALUES (?,?,?)", [(cap["id"], stage, status) for stage, status in cap["stages"].items()])
        con.executemany("INSERT INTO evidence VALUES (?,?,?,?)", [(cap["id"], e["kind"], e["reference"], e.get("detail", "")) for e in cap["evidence"]])
        for c in constructs:
            if any(fnmatch.fnmatchcase(c["name"], pattern) for pattern in cap.get("upstream", [])):
                con.execute("INSERT INTO construct_capability VALUES (?,?)", (c["id"], cap["id"]))
                # Association gives a route to the review; it is not individual behavior evidence.
                con.execute("UPDATE upstream_construct SET review_status='linked' WHERE id=?", (c["id"],))
    for construct_id, review in reviews.items():
        con.execute("INSERT INTO upstream_review VALUES (?,?,?,?,?,?,?)", (
            construct_id, review["source_scope"], packed(review["formats"]), review["disposition"],
            review["reason"], review.get("primary_capability"), review.get("model_declaration")))
        con.execute("UPDATE upstream_construct SET review_status='reviewed' WHERE id=?", (construct_id,))
        if review.get("primary_capability"):
            con.execute("INSERT OR IGNORE INTO construct_capability VALUES (?,?)", (construct_id, review["primary_capability"]))
        for capability in review.get("secondary_capabilities", []):
            con.execute("INSERT INTO upstream_secondary_capability VALUES (?,?)", (construct_id, capability))
            con.execute("INSERT OR IGNORE INTO construct_capability VALUES (?,?)", (construct_id, capability))
    model_constructs = {construct["name"]: construct for construct in constructs
                        if construct["kind"] in ("field", "set", "enum-member") and "/model/" in construct["path"]}
    for declaration, review in model_reviews.items():
        construct_id = model_constructs[declaration]["id"]
        con.execute("INSERT INTO upstream_model_review VALUES (?,?,?,?,?,?)", (
            declaration, construct_id, packed(review["formats"]), review["disposition"],
            review["reason"], review["primary_capability"]))
        con.execute("UPDATE upstream_construct SET review_status='reviewed' WHERE id=?", (construct_id,))
        con.execute("INSERT OR IGNORE INTO construct_capability VALUES (?,?)", (construct_id, review["primary_capability"]))
        for capability in review.get("secondary_capabilities", []):
            con.execute("INSERT OR IGNORE INTO construct_capability VALUES (?,?)", (construct_id, capability))
    for kind, dispositions, cases in (
        ("public-field", "fieldDispositions", "fieldCases"),
        ("wire-field", "wireFieldDispositions", "wireFieldCases")):
        for disposition, names in ledger["semanticContracts"][dispositions].items():
            for name in names:
                con.execute("INSERT INTO obligation VALUES (?,?,?,?)", (kind, name, disposition, packed(ledger["semanticMatrix"][cases].get(name, []))))
    for dispatch in ledger["semanticContracts"]["sourceDispatches"]:
        for name, disposition in dispatch["cases"].items():
            con.execute("INSERT INTO obligation VALUES (?,?,?,?)", ("go-dispatch", f"{dispatch['function']}:{dispatch['selector']}:{name}", disposition, packed(dispatch)))
    for case in ledger["semanticMatrix"]["cases"]:
        con.execute("INSERT INTO matrix_case VALUES (?,?)", (case["id"], packed(case)))
    for claim in ledger["semanticMatrix"]["capabilityClaims"]:
        con.execute("INSERT INTO support_claim VALUES (?,?,?,?,?,?,?,?,?,?,?,?)", (
            claim["capability"], claim["stage"], claim["case"], packed(claim["source"]), claim["value"],
            claim["assertionStage"], claim["obligation"], claim.get("serialization"),
            claim.get("reportAssertion"), claim.get("reportNotApplicable"),
            packed(claim["independentEvidence"]) if claim.get("independentEvidence") else None,
            packed(claim["independentLimit"]) if claim.get("independentLimit") else None))
    for name, cases in ledger["semanticMatrix"]["enumCases"].items():
        con.execute("INSERT INTO obligation VALUES (?,?,?,?)", ("public-enum", name, "behavior-linked", packed(cases)))
    for f in read_json(ROOT / "conformance/fixture-inventory.json")["fixtures"]:
        con.execute("INSERT INTO fixture VALUES (?,?,?,?)", (f["path"], f["format"], f["sha256"], packed(f)))
    for f in read_json(ROOT / "conformance/corpus-snapshot.json")["fixtures"]:
        for d in f["diagnostics"]:
            con.execute("INSERT INTO corpus_diagnostic VALUES (?,?,?,?,?)", (f["path"], d["code"], d["kind"], d["count"], packed(d)))
    for t in read_json(ROOT / "conformance/upstream-inventory.json")["importerCases"]:
        con.execute("INSERT INTO upstream_test VALUES (?,?)", (t["name"], packed(t)))
    for f in upstream_fixtures():
        con.execute("INSERT INTO upstream_fixture VALUES (?,?,?)", (f["path"], f["blob_sha1"], packed(f["local_matches"])))
    for issue in catalog.get("issues", []):
        con.execute("INSERT INTO issue VALUES (:number,:state,:url,:title,:checked_at)", issue)
    website = read_json(HERE / "website-features.json")
    con.execute("INSERT INTO metadata VALUES ('website_fetched_at',?)", (website["fetched_at"],))
    for page in website["pages"]:
        for row in page["rows"]:
            mapping = catalog["website_mapping"].get(row["feature"])
            if not mapping:
                raise ValueError(f"Unmapped website feature: {row['feature']}")
            cursor = con.execute("INSERT INTO website_feature(url,format,domain,feature,model,reading,rendering,audio,alphatex) VALUES (?,?,?,?,?,?,?,?,?)", (
                page["url"], page["format"], row["domain"], row["feature"], row["model"], row["reading"], row["rendering"], row["audio"], row["alphaTex"]))
            con.executemany("INSERT INTO website_capability VALUES (?,?)", [(cursor.lastrowid, cap) for cap in mapping])
    if (HERE / "probe-results.json").exists():
        probe = read_json(HERE / "probe-results.json")
        con.execute("INSERT INTO metadata VALUES ('probe_metadata',?)", (packed({k: v for k, v in probe.items() if k != "fixtures"}),))
        fresh = (probe["input_hashes"] == input_hashes() and probe["oracle"] == oracle
                 and probe["probe_sha256"] == sha(HERE / "probe.mjs")
                 and probe.get("bridge_sha256") == sha(HERE / "probe.go"))
        con.execute("INSERT INTO metadata VALUES ('probe_fresh',?)", (str(fresh).lower(),))
        for f in probe["fixtures"]:
            con.execute("INSERT INTO probe_result VALUES (?,?,?,?,?,?,?)", (f["path"], f.get("parseError"), f.get("exportError"), f.get("sourceConsumerError"), f.get("targetConsumerError"), packed(f["diagnostics"]), packed(f["report"])))
            for c in f["comparisons"]:
                con.execute("INSERT INTO probe_comparison VALUES (?,?,?,?,?,?,?,?)", (f["path"], c["capability"], None if c["source"] is None else len(c["source"]), None if c["target"] is None else len(c["target"]), c["equal"], c["comparisonStatus"], packed(c["source"]), None if c["target"] is None else packed(c["target"])))
    backlog.populate(con, catalog)
    con.commit()
    if con.execute("PRAGMA integrity_check").fetchone()[0] != "ok" or con.execute("PRAGMA foreign_key_check").fetchall():
        raise ValueError("Database integrity check failed")
    con.close()


def logical_dump(path):
    with closing(sqlite3.connect(f"file:{path}?mode=ro", uri=True)) as con:
        return "\n".join(con.iterdump())


def refresh(check=False):
    descriptor, temporary = tempfile.mkstemp(suffix=".sqlite", dir=HERE)
    os.close(descriptor)
    try:
        build(temporary)
        if check:
            if not DATABASE.exists() or logical_dump(temporary) != logical_dump(DATABASE):
                raise ValueError("Capability database is stale. Review changes, then run manage.py refresh.")
            if not (HERE / "CAPABILITIES.md").exists() or (HERE / "CAPABILITIES.md").read_text() != report(temporary):
                raise ValueError("Capability report is stale. Run manage.py refresh.")
            if (HERE / "BACKLOG.md").read_text() != backlog.report(backlog.load(), backlog.read(backlog.META)):
                raise ValueError("Backlog report is stale. Run manage.py refresh.")
            print("Capability database matches catalog, source inventory, ledger, and probe receipt.")
        else:
            markdown = report(temporary)
            os.replace(temporary, DATABASE)
            (HERE / "CAPABILITIES.md").write_text(markdown)
            (HERE / "BACKLOG.md").write_text(backlog.report(backlog.load(), backlog.read(backlog.META)))
            print(f"Updated {DATABASE.relative_to(ROOT)}")
    finally:
        Path(temporary).unlink(missing_ok=True)


def query(sql):
    with closing(sqlite3.connect(f"file:{DATABASE}?mode=ro", uri=True)) as con:
        cursor = con.execute(sql)
        print("\t".join(c[0] for c in cursor.description))
        for row in cursor:
            print("\t".join("" if v is None else str(v) for v in row))


def report(path):
    with closing(sqlite3.connect(path)) as con:
        con.row_factory = sqlite3.Row
        meta = dict(con.execute("SELECT key,value FROM metadata"))
        oracle = json.loads(meta["oracle"])
        count = lambda table: con.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0]
        lines = ["# Capability inventory", "", "Generated by `python3 conformance/capabilities/manage.py refresh`.", "",
                 f"Review date: {meta['reviewed_at']}. AlphaTab: {oracle['version']} (`{oracle['sourceRevision']}`).", "",
                 f"The inventory contains {count('capability')} capability rows and {count('website_feature')} mapped format-documentation rows.",
                 f"The pinned source inventory contains {count('upstream_construct')} constructs from {count('source_file')} files.",
                 f"Exact importer reviews classify {count('upstream_review')} assignments and dispatches and link {count('upstream_model_review')} importer-populated model declarations.",
                 f"There are {count('missing_upstream_fixtures')} upstream fixtures without a byte-identical local fixture.", "",
                 "Support ratings describe the scope in each finding. Partial and unverified rows receive no completion credit.",
                 "A linked source construct has a capability association, not individual behavior proof.", "",
                 "| Stage | Supported | Partial | Missing | Unverified |", "| --- | ---: | ---: | ---: | ---: |"]
        for stage in ("import", "model", "export"):
            counts = dict(con.execute("SELECT status,capabilities FROM progress WHERE stage=?", (stage,)))
            lines.append(f"| {stage} | " + " | ".join(str(counts.get(s, 0)) for s in STATUSES[:4]) + " |")
        complete = con.execute("SELECT COUNT(*) FROM capability_status WHERE scope='guitar-pro' AND import_status='supported' AND model_status='supported' AND export_status='supported'").fetchone()[0]
        lines += ["", f"All three stages have a supported rating in {complete} rows. This is a checklist count, not a percentage of all musical behavior.", "",
                  "## Runtime probe", "", f"The receipt contains {count('probe_result')} input files. Probe freshness against the current source: `{meta.get('probe_fresh', 'unavailable')}`.",
                  "Raw consumer differences require review. Default-only cases do not prove feature support. Source and target consumer failures are counted separately.", "",
                  "| Capability | Non-default source | Default-only | Differences | Source blocked | Target blocked |",
                  "| --- | ---: | ---: | ---: | ---: | ---: |"]
        for row in con.execute("SELECT * FROM probe_coverage WHERE fixtures>0 ORDER BY differing_fixtures DESC,title"):
            lines.append(f"| {row['title']} | {row['nondefault_fixtures']} | {row['default_only_fixtures']} | {row['differing_fixtures']} | {row['source_blocked_fixtures']} | {row['target_blocked_fixtures']} |")
        lines += ["", "## Reviewed capabilities", "", "Priority 1 affects core semantics or audit confidence. Priority 2 covers techniques and expressions. Priority 3 covers display details or scope extensions.", ""]
        for row in con.execute("SELECT * FROM capability_status ORDER BY scope DESC,domain,priority,id"):
            lines += [f"### {row['id']}: {row['title']}", "",
                      f"{row['domain']}. Priority {row['priority']}. Formats: {', '.join(json.loads(row['formats']))}. Scope: {row['scope']}.", "",
                      f"Import: **{row['import_status']}**. Model: **{row['model_status']}**. GP8 export: **{row['export_status']}**.", "",
                      row['finding'], "", "Completion criterion: " + row['acceptance'], ""]
            work = con.execute("SELECT id,title,issue_url FROM work_item WHERE capability_id=? ORDER BY priority,id", (row["id"],)).fetchall()
            if work:
                links = [f"[{w['title']}]({w['issue_url'] or ('work-items/' + w['id'] + '.json')})" for w in work]
                lines += ["Bounded work: " + "; ".join(links) + ".", ""]
        return "\n".join(lines)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("refresh")
    sub.add_parser("check")
    sub.add_parser("summary")
    sub.add_parser("gaps")
    sub.add_parser("ready")
    q = sub.add_parser("query")
    q.add_argument("sql")
    args = parser.parse_args()
    if args.command in ("refresh", "check"):
        refresh(args.command == "check")
    elif args.command == "summary":
        query("SELECT * FROM progress ORDER BY stage,status")
    elif args.command == "ready":
        query("SELECT id,kind,priority,title,issue_url FROM ready_work ORDER BY priority,kind,id")
    elif args.command == "gaps":
        query("SELECT id,priority,title,import_status,model_status,export_status FROM gaps ORDER BY priority,domain,id")
    else:
        query(args.sql)


if __name__ == "__main__":
    main()
