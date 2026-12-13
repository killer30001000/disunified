#!/usr/bin/env python3
"""Reconstruct a single reviewed data block from standard input.

--synthetic-v1 handles mock declarations. --v6-20250710-rel71093 handles
only M2.2 form, system and port metadata. --v6-20250710-rel71093-form-order
checks the M2.3b empty form declaration. --v6-20250710-rel71093-system-review
checks the post-login identity display and the reviewed declaration subset.
Never supply captures, request data, HTML or session material.
See docs/marvelous/SESSION-EVIDENCE.md.
"""

import json
import re
import sys


LIMIT = 4096
MODEL = "TL-SG108E(UN) V6.0"
FIRMWARE = "1.0.0 Build 20250710 Rel.71093"
FORM_NAMES = ["logon", "password", "username"]
SYSTEM_FIELDS = ("descriStr", "macStr", "ipStr", "netmaskStr", "gatewayStr",
                 "firmwareStr", "hardwareStr")
PORT_FIELDS = ("state", "trunk_info", "spd_cfg", "spd_act", "fc_cfg", "fc_act")
IDENTITY = (b'var info_ds = {"hardwareStr":["TL-SG108E(UN) V6.0"],'
            b'"firmwareStr":["synthetic-v1"],"macStr":["')
PANEL = b"var max_port_num = 8;\nvar all_info = "

# Rebuild from constants. Even the pattern of missing counters and active
# ports can disclose site information. Every example value is synthetic.
SAFE_SYSTEM = IDENTITY + b'02:00:00:00:00:08"]};\n'
SAFE_PORTS = PANEL + (
    b'{\n  "state":[true,true,false,true,true,true,true,true],\n'
    b'  "spd_cfg":[1,1,1,5,1,1,1,1],\n'
    b'  "spd_act":[6,"down","down",5,2,3,4,5]\n};\n'
)
SAFE_STATS = PANEL + b'{"pkts":[0,null,13,71,29,53,2,41,97,5,11,101,17,31,43,7]};\n'


def array(item, size):
    """Capture exactly size literal slots, without JSON or script decoding."""
    atom = b"(?:" + item + b")"
    return rb"\[(" + b",".join([atom] * size) + rb")\]"


# Match the entire input in fixed field order. Unknown or repeated keys,
# escapes, markup, extra declarations and other spellings fail closed.
SYSTEM = re.compile(re.escape(IDENTITY) + rb'((?:[0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2})"\]};\n?')
PORTS = re.compile(
    re.escape(PANEL) + rb'\{[ \n]*"state":' + array(b"true|false", 8)
    + rb',[ \n]*"spd_cfg":' + array(b"[1-6]", 8)
    + rb',[ \n]*"spd_act":' + array(b'[2-6]|"down"', 8) + rb"[ \n]*};\n?"
)
STATS = re.compile(re.escape(PANEL) + rb'\{"pkts":'
                   + array(b"null|0|[1-9][0-9]{0,19}", 16) + rb"};\n?")


def reconstruct(data):
    if len(data) > LIMIT:
        return None
    if match := SYSTEM.fullmatch(data):
        mac = match[1]
        if int(mac[:2], 16) & 1 or mac == b"00:00:00:00:00:00":
            return None
        return SAFE_SYSTEM
    if match := PORTS.fullmatch(data):
        columns = [column.split(b",") for column in match.groups()]
        for state, config, actual in zip(*columns):
            if actual != b'"down"' and (state != b"true" or config not in (b"1", actual)):
                return None
        return SAFE_PORTS
    if match := STATS.fullmatch(data):
        if all(slot == b"null" or int(slot) < 2**64 for slot in match[1].split(b",")):
            return SAFE_STATS
    return None


def unique_fields(pairs):
    fields = dict(pairs)
    if len(fields) != len(pairs):
        raise ValueError
    return fields


def reviewed_number(token):
    # Reject alternate spellings including -0, floats and exponent notation.
    if token not in ("0", "8"):
        raise ValueError
    return int(token)


def decode_metadata(data):
    # Manual transcription of structure only. None of the reviewed literals
    # needs escapes. Reject duplicates at every depth before comparing keys.
    if len(data) > LIMIT or not data.isascii() or b"\\" in data or b"\0" in data:
        return None
    try:
        obj = json.loads(data.decode("ascii"), object_pairs_hook=unique_fields,
                         parse_int=reviewed_number, parse_float=reviewed_number,
                         parse_constant=reviewed_number)
    except (ValueError, RecursionError):
        return None
    if not isinstance(obj, dict) or obj.get("model") != MODEL or obj.get("firmware") != FIRMWARE:
        return None
    return obj


def canonical(obj, clean):
    if obj != clean:
        return None
    return (json.dumps(clean, separators=(",", ":")) + "\n").encode("ascii")


def reviewed_form_order(data):
    # This order was reported on the empty form. It says nothing about
    # submitted bytes. No control values or session fields are accepted.
    return canonical(decode_metadata(data), {
        "model": MODEL, "firmware": FIRMWARE,
        "form_declaration": {"method": "POST", "action": "/logon.cgi",
                             "order": ["username", "password", "logon"],
                             "enctype": "not_observed"},
    })


def reviewed_system(data):
    # The marker describes a visual comparison. Never accept response text,
    # wire metadata or fields from the rest of the system object.
    return canonical(decode_metadata(data), {
        "model": MODEL, "firmware": FIRMWARE,
        "system_review": {
            "post_login_view": "matching_system_info",
            "keyword": "var", "name": "info_ds", "assignment": "=",
            "braces": "{}", "terminator": ";",
            "identity_fields": {
                "keys": "unquoted", "separator": ":", "arrays": "[]", "quotes": "double",
                "firmwareStr": FIRMWARE, "hardwareStr": MODEL,
            },
        },
    })


def reviewed_metadata(data):
    obj = decode_metadata(data)
    if obj is None:
        return None
    clean = {"model": MODEL, "firmware": FIRMWARE}
    if "info_ds" in obj:
        # Preserve the reviewed order and singleton dimensions only.
        # Reject all element values and alternate cardinalities.
        clean["info_ds"] = [[key, "string[1]"] for key in SYSTEM_FIELDS]
    elif isinstance(obj.get("port_view"), dict):
        # JSON false compares equal to Python zero. Check the exact type.
        tail = obj["port_view"].get("common_tail")
        if not isinstance(tail, list) or not all(type(item) is int for item in tail):
            return None
        clean["port_view"] = {
            "method": "GET", "path": "/PortSettingRpm.htm",
            "declaration": "var", "keys": "unquoted", "arrays": "[]",
            "max_port_num": 8,
            "all_info": [[key, "int[10]"] for key in PORT_FIELDS],
            "common_tail": [0, 0],
        }
    elif isinstance(obj.get("form"), dict):
        names = obj["form"].get("names")
        if not isinstance(names, list) or not all(isinstance(n, str) for n in names):
            return None
        # M2.2 observed only the name set. Preserve that profile's contract.
        obj["form"]["names"] = sorted(names)
        clean["form"] = {"method": "POST", "action": "/logon.cgi", "names": FORM_NAMES}
    else:
        return None
    return canonical(obj, clean)


def main():
    profiles = {
        "--synthetic-v1": reconstruct,
        "--v6-20250710-rel71093": reviewed_metadata,
        "--v6-20250710-rel71093-form-order": reviewed_form_order,
        "--v6-20250710-rel71093-system-review": reviewed_system,
    }
    profile = profiles.get(sys.argv[1]) if len(sys.argv) == 2 else None
    if profile and sys.stdin and not sys.stdin.isatty():
        try:
            result = profile(sys.stdin.buffer.read(LIMIT + 1))
            if result is not None:
                sys.stdout.buffer.write(result)
                return 0
        except OSError:
            pass
    sys.stderr.write("fixture rejected\n")
    return 1


if __name__ == "__main__":
    sys.exit(main())
