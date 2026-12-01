#!/usr/bin/env python3
"""Offline repository checks; native schema and behavior are checked in CI."""

from __future__ import annotations

import hashlib
import json
import re
import sys
from pathlib import Path, PurePosixPath
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[1]
SECTIONS = {
    "dns": {"servers", "rules"},
    "route": {"rule_set", "rules"},
    "mitm": {"hosts"},
    "http_rewrite": {
        "url_rewrite", "header_rewrite", "body_rewrite", "map_local", "map_remote", "resources",
    },
    "scripts": {"http", "stream", "cron", "event", "generic", "resources"},
}
ROOT_KEYS = {"format", "version", "name", "description", "panels", *SECTIONS}


class Invalid(ValueError):
    pass


def require(condition: bool, message: str) -> None:
    if not condition:
        raise Invalid(message)


def object_pairs(pairs: list[tuple[str, object]]) -> dict:
    result = {}
    for key, value in pairs:
        require(key not in result, f"duplicate JSON key {key!r}")
        result[key] = value
    return result


def reject_constant(value: str) -> None:
    raise Invalid(f"invalid JSON constant {value}")


def read_json(path: Path) -> dict:
    try:
        # The native reader accepts a UTF-8 BOM; it does not permit comments.
        result = json.loads(path.read_text(encoding="utf-8-sig"),
                            object_pairs_hook=object_pairs, parse_constant=reject_constant)
    except (OSError, UnicodeError, ValueError, RecursionError) as exc:
        raise Invalid(f"{path.relative_to(ROOT)}: {exc}") from exc
    require(isinstance(result, dict), f"{path.relative_to(ROOT)}: root must be an object")
    return result


def format_version(value: dict, expected: str, label: str) -> None:
    require(value.get("format") == expected, f"{label}: expected format {expected}")
    require(type(value.get("version")) is int and value["version"] == 1,
            f"{label}: version must be integer 1")


def check_keys(value: dict, allowed: set[str], label: str) -> None:
    require(not (extra := set(value) - allowed), f"{label}: unsupported fields {sorted(extra)}")


def text(value: object, label: str) -> None:
    require(isinstance(value, str) and bool(value.strip()), f"{label}: expected nonempty string")


def string_list(value: object, label: str) -> None:
    require(isinstance(value, list), f"{label}: expected array")
    for item in value:
        text(item, label)


def module_document(value: dict, label: str) -> None:
    format_version(value, "b-box-module", label)
    check_keys(value, ROOT_KEYS, label)
    for field in ("name", "description"):
        if field in value:
            require(isinstance(value[field], str), f"{label}.{field}: expected string")
    for section, keys in SECTIONS.items():
        if section not in value:
            continue
        content = value[section]
        require(isinstance(content, dict), f"{label}.{section}: expected object")
        check_keys(content, keys, f"{label}.{section}")
        for field, items in content.items():
            address = f"{label}.{section}.{field}"
            if field == "resources":
                require(isinstance(items, dict), f"{address}: expected object")
                for name, resource in items.items():
                    text(name, address)
                    require(isinstance(resource, dict), f"{address}.{name}: expected object")
                    check_keys(resource, {"data_type", "data", "update_interval"}, address)
            else:
                require(isinstance(items, list), f"{address}: expected array")
                for item in items:
                    if section == "mitm":
                        text(item, address)
                    else:
                        require(isinstance(item, dict), f"{address}: expected native rule objects")
    if "panels" in value:
        require(isinstance(value["panels"], list) and all(isinstance(v, dict) for v in value["panels"]),
                f"{label}.panels: expected object array")
    # Rule fields and regular expressions belong to the pinned core's decoders.


def repository_path(value: object, label: str) -> Path:
    text(value, label)
    require("\\" not in value, f"{label}: use POSIX relative paths")
    relative = PurePosixPath(value)
    require(not relative.is_absolute() and ".." not in relative.parts and relative.as_posix() == value,
            f"{label}: expected normalized repository-relative path")
    path = ROOT / value
    require(not path.is_symlink() and path.is_file(), f"{label}: missing regular file {value}")
    require(path.resolve().is_relative_to(ROOT), f"{label}: path escapes repository")
    return path


def markdown_anchors(path: Path) -> set[str]:
    content = path.read_text(encoding="utf-8")
    anchors = set(re.findall(r'<(?:a|h[1-6])\b[^>]*\bid=["\']([^"\']+)', content))
    counts = {}
    for title in re.findall(r"^#{1,6}\s+(.+?)\s*#*\s*$", content, flags=re.MULTILINE):
        title = re.sub(r"<[^>]+>", "", title).lower()
        slug = "".join(c for c in title if c.isalnum() or c in " _-").replace(" ", "-")
        index = counts.get(slug, 0)
        counts[slug] = index + 1
        anchors.add(slug if index == 0 else f"{slug}-{index}")
    return anchors


def local_link(source: Path, target: str) -> None:
    parts = urlsplit(unquote(target))
    if parts.scheme or parts.netloc or target.startswith("//"):
        return
    require(not parts.query, f"{source.relative_to(ROOT)}: local link query unsupported: {target}")
    path = (source.parent / parts.path).resolve() if parts.path else source
    require(path.is_relative_to(ROOT) and path.exists(),
            f"{source.relative_to(ROOT)}: broken or escaping local link {target}")
    if parts.fragment and path.suffix.lower() == ".md":
        require(parts.fragment in markdown_anchors(path),
                f"{source.relative_to(ROOT)}: missing Markdown anchor {target}")


def check_document_links() -> int:
    count = 0
    paths = [path for path in ROOT.rglob("*.md")
             if not any(part.startswith(".") for part in path.relative_to(ROOT).parts)]
    for path in paths:
        content = path.read_text(encoding="utf-8")
        # Ignore fenced code so illustrative links are not treated as publication links.
        content = re.sub(r"^```[^\n]*\n.*?^```\s*$", "", content,
                         flags=re.MULTILINE | re.DOTALL)
        inline = re.findall(r"!?\[[^\]\n]*\]\(\s*(<[^>]+>|[^\s)]+)(?:\s+[\"'][^\n]*?[\"'])?\s*\)", content)
        references = re.findall(r"^\s*\[[^\]]+\]:\s*(<[^>]+>|\S+)", content, re.MULTILINE)
        for target in inline + references:
            local_link(path, target.strip("<>"))
            count += 1
    return count


def header_object(value: object, label: str) -> None:
    require(isinstance(value, dict), f"{label}: expected header object")
    folded = set()
    for key, values in value.items():
        text(key, label)
        require(key.lower() not in folded, f"{label}: duplicate case-insensitive header {key}")
        folded.add(key.lower())
        require(isinstance(values, list) and all(isinstance(v, str) for v in values),
                f"{label}.{key}: expected string array")


def check_cases(modules: dict[str, dict]) -> tuple[int, int]:
    fixture = read_json(ROOT / "tests/cases.json")
    format_version(fixture, "b-box-module-cases", "tests/cases.json")
    require(isinstance(fixture.get("cases"), list) and fixture["cases"], "cases: expected nonempty array")
    positive, negative, missing, covered, ids = set(), set(), set(), set(), set()
    for case in fixture["cases"]:
        require(isinstance(case, dict), "case must be an object")
        text(case.get("id"), "case.id")
        require(case["id"] not in ids, f"duplicate case id {case['id']}")
        ids.add(case["id"])
        module_id = case.get("module")
        require(module_id in modules, f"case {case['id']}: unknown module {module_id}")
        text(case.get("url"), f"case {case['id']}.url")
        parsed = urlsplit(case["url"])
        require(parsed.scheme in {"http", "https"} and bool(parsed.hostname), "case URL must be absolute HTTP(S)")
        header_object(case.get("request_headers"), f"case {case['id']}.request_headers")
        expected = case.get("expected")
        require(isinstance(expected, dict), "case.expected must be an object")
        require(type(expected.get("status")) is int and (expected["status"] == 0 or 100 <= expected["status"] <= 599),
                "case status must be 0 or an HTTP status code")
        header_object(expected.get("headers"), f"case {case['id']}.expected.headers")
        if 300 <= expected["status"] <= 399:
            text(expected.get("location"), "redirect location")
        matched = case.get("matched_rules")
        require(isinstance(matched, list) and all(isinstance(v, str) for v in matched), "matched_rules must be string array")
        rewrite = modules[module_id].get("http_rewrite", {})
        rules = {f"{kind}:{index}": rule for kind in ("url_rewrite", "header_rewrite")
                 for index, rule in enumerate(rewrite.get(kind, []))}
        require(set(matched) <= rules.keys(), f"case {case['id']}: unknown matched rule")
        covered.add(module_id)
        for key, rule in rules.items():
            identity = (module_id, key)
            (positive if key in matched else negative).add(identity)
            if key in matched and key.startswith("header_rewrite:") and rule.get("operation") == "replace":
                header = rule.get("header", "").lower()
                if not any(key.lower() == header and values for key, values in case["request_headers"].items()):
                    require(not any(key.lower() == header for key in expected["headers"]),
                            f"case {case['id']}: replace must not add a missing header")
                    missing.add(identity)
    require(covered == set(modules), f"fixtures do not cover modules {set(modules) - covered}")
    for module_id, module in modules.items():
        for kind in ("url_rewrite", "header_rewrite"):
            for index, rule in enumerate(module.get("http_rewrite", {}).get(kind, [])):
                identity = (module_id, f"{kind}:{index}")
                require(identity in positive and identity in negative, f"missing positive/negative fixture for {identity}")
                if kind == "header_rewrite" and rule.get("operation") == "replace":
                    require(identity in missing, f"missing absent-header fixture for {identity}")
    mitm = fixture.get("mitm_cases")
    require(isinstance(mitm, list) and mitm, "mitm_cases: expected nonempty array")
    mitm_covered = set()
    for case in mitm:
        require(isinstance(case, dict) and case.get("module") in modules, "MITM case has unknown module")
        text(case.get("id"), "mitm_case.id")
        require(case["id"] not in ids, f"duplicate case id {case['id']}")
        ids.add(case["id"])
        text(case.get("host"), "mitm_case.host")
        require(type(case.get("port")) is int and 1 <= case["port"] <= 65535, "MITM port must be valid")
        require(type(case.get("expected")) is bool, "MITM expected must be boolean")
        require(type(case.get("sniffed_sni", False)) is bool, "MITM sniffed_sni must be boolean")
        mitm_covered.add((case["module"], case["expected"]))
    for module_id in modules:
        require((module_id, False) in mitm_covered, f"MITM fixtures need negative scope for {module_id}")
        if modules[module_id].get("mitm", {}).get("hosts"):
            require((module_id, True) in mitm_covered, f"MITM fixtures need positive scope for {module_id}")
    return len(fixture["cases"]), len(mitm)


def main() -> None:
    require(len(sys.argv) == 1, "usage: python3 tools/validate.py")
    compatibility = read_json(ROOT / "compatibility.json")
    format_version(compatibility, "b-box-module-compatibility", "compatibility.json")
    for component in ("core", "app"):
        value = compatibility.get(component)
        require(isinstance(value, dict), f"compatibility.{component}: expected object")
        require(bool(re.fullmatch(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+", value.get("repository", ""))), "invalid repository slug")
        require(bool(re.fullmatch(r"[0-9a-f]{40}", value.get("sha", ""))), "compatibility must pin full commit SHA")
    require(bool(re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", compatibility["core"].get("go_version", ""))), "invalid Go version")
    catalog = read_json(ROOT / "catalog.json")
    format_version(catalog, "b-box-module-catalog", "catalog.json")
    require(isinstance(catalog.get("modules"), list) and catalog["modules"], "catalog.modules must be nonempty array")
    modules, paths = {}, set()
    for entry in catalog["modules"]:
        require(isinstance(entry, dict), "catalog entries must be objects")
        required = {"id", "name", "path", "sha256", "summary", "source", "requirements", "limitations"}
        require(required <= entry.keys(), f"catalog entry misses {required - entry.keys()}")
        module_id = entry["id"]
        require(isinstance(module_id, str) and bool(re.fullmatch(r"[a-z0-9]+(?:-[a-z0-9]+)*", module_id)), "invalid module id")
        require(module_id not in modules, f"duplicate catalog id {module_id}")
        path = repository_path(entry["path"], "catalog.path")
        require(path.suffix == ".bbmd" and path.parent == ROOT / "modules", "catalog module must be in modules/*.bbmd")
        require(entry["path"] == f"modules/{module_id}.bbmd", "module id and filename differ")
        require(entry["path"] not in paths, "duplicate catalog path")
        paths.add(entry["path"])
        require(entry["sha256"] == hashlib.sha256(path.read_bytes()).hexdigest(), f"{entry['path']}: catalog SHA-256 mismatch")
        module = read_json(path)
        module_document(module, entry["path"])
        require(module.get("name") == entry["name"], f"{module_id}: catalog and module names differ")
        for field in ("name", "summary", "source"):
            text(entry[field], f"catalog.{field}")
        for field in ("requirements", "limitations"):
            string_list(entry[field], f"catalog.{field}")
        local_link(ROOT / "catalog.json", entry["source"])
        modules[module_id] = module
    actual = {p.relative_to(ROOT).as_posix() for p in (ROOT / "modules").rglob("*.bbmd")}
    require(paths == actual, f"catalog/module file mismatch: {paths ^ actual}")
    case_count, mitm_count = check_cases(modules)
    link_count = check_document_links()
    print(f"PASS: {len(modules)} modules, {case_count} HTTP cases, {mitm_count} MITM cases, {link_count} Markdown links")
    print(f"Native behavior requires CI: core {compatibility['core']['sha']}, Go {compatibility['core']['go_version']}")


if __name__ == "__main__":
    try:
        main()
    except (Invalid, OSError, UnicodeError, TypeError) as exc:
        print(f"FAIL: {exc}", file=sys.stderr)
        raise SystemExit(1)
