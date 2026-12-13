#!/usr/bin/env python3
"""Exercise the offline scrubber using only synthetic inputs."""

import json
from pathlib import Path
import subprocess
import sys
import unittest


SCRIPT = Path(__file__).with_name("sanitize-tplink-easy-smart.py")
SAMPLES = SCRIPT.parent.parent / "internal/drivers/tplink-easy-smart/testdata/synthetic"


def declaration(name):
    page = (SAMPLES / (name + ".htm")).read_bytes()
    return page.split(b"<script>\n", 1)[1].split(b"</script>", 1)[0]


SYSTEM = declaration("system")
PORTS = declaration("ports")
STATS = declaration("statistics")
MAC = b"02:00:00:00:00:08"
BUILD = ("--v6-20250710-rel71093",)


def mock_form():
    # Construct metadata with a deliberately shuffled set of field names.
    # Never supply form values, request data or a page.
    return {"model": "TL-SG108E(UN) V6.0", "firmware": "1.0.0 Build 20250710 Rel.71093",
            "form": {"method": "POST", "action": "/logon.cgi",
                     "names": ["password", "username", "logon"]}}


def mock_system_shape():
    # One string per field in this observation. No array value is needed.
    return {"model": "TL-SG108E(UN) V6.0", "firmware": "1.0.0 Build 20250710 Rel.71093",
            "info_ds": [[name, "string[1]"] for name in (
                "descriStr", "macStr", "ipStr", "netmaskStr", "gatewayStr",
                "firmwareStr", "hardwareStr")]}


def mock_port_shape():
    # No per-port values, counters, state pattern or aggregation data.
    return {"model": "TL-SG108E(UN) V6.0", "firmware": "1.0.0 Build 20250710 Rel.71093",
            "port_view": {"method": "GET", "path": "/PortSettingRpm.htm",
                          "declaration": "var", "keys": "unquoted", "arrays": "[]",
                          "max_port_num": 8, "common_tail": [0, 0],
                          "all_info": [[name, "int[10]"] for name in (
                              "state", "trunk_info", "spd_cfg", "spd_act", "fc_cfg", "fc_act")]}}


class ScrubberTest(unittest.TestCase):
    def invoke(self, data, args=("--synthetic-v1",)):
        return subprocess.run([sys.executable, "-I", "-B", SCRIPT, *args], input=data,
                              capture_output=True, timeout=5)

    def reject(self, data, **kwargs):
        result = self.invoke(data, **kwargs)
        self.assertEqual(result.returncode, 1)
        self.assertEqual(result.stdout, b"")
        self.assertEqual(result.stderr, b"fixture rejected\n")

    def test_reconstruct_and_repeat(self):
        for original, changed in (
            (SYSTEM, SYSTEM.replace(MAC, b"02:00:00:ab:cd:ef")),
            (PORTS, PORTS.replace(b"true,true,false", b"true,false,false")
                         .replace(b'[6,"down"', b'[4,"down"')),
            (STATS, STATS.replace(b"0,null,13", b"null,0,18446744073709551615")),
        ):
            self.assertNotEqual(original, changed)
            for data in (changed, original):
                result = self.invoke(data)
                self.assertEqual(result.returncode, 0)
                self.assertEqual(result.stderr, b"")
                self.assertEqual(result.stdout, original)
                self.assertEqual(self.invoke(result.stdout).stdout, result.stdout)

    def test_profile_required_and_pinned(self):
        self.reject(SYSTEM, args=())
        self.reject(SYSTEM, args=("--unknown",))
        self.reject(SYSTEM, args=("--synthetic-v1", "extra"))
        self.reject(SYSTEM.replace(b"V6.0", b"V6.1"))
        self.reject(SYSTEM.replace(b"synthetic-v1", b"synthetic-v2"))
        # A published version in a mock declaration cannot establish a device schema.
        self.reject(SYSTEM.replace(b"synthetic-v1", b"1.0.0 Build 20250710 Rel.71093"))

    def test_build_form_name_set(self):
        sample = mock_form()
        data = json.dumps(sample).encode()
        result = self.invoke(data, BUILD)
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stderr, b"")
        sample["form"]["names"].sort()
        self.assertEqual(json.loads(result.stdout), sample)
        self.assertEqual(self.invoke(result.stdout, BUILD).stdout, result.stdout)
        self.reject(data)

    def test_build_system_shape(self):
        sample = mock_system_shape()
        data = json.dumps(sample).encode()
        result = self.invoke(data, BUILD)
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stderr, b"")
        self.assertEqual(json.loads(result.stdout), sample)
        self.assertEqual(self.invoke(result.stdout, BUILD).stdout, result.stdout)
        self.reject(data)

    def test_build_port_shape(self):
        sample = mock_port_shape()
        data = json.dumps(sample).encode()
        result = self.invoke(data, BUILD)
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stderr, b"")
        self.assertEqual(json.loads(result.stdout), sample)
        self.assertEqual(self.invoke(result.stdout, BUILD).stdout, result.stdout)
        self.reject(data)

    def test_ui_tables_cannot_supply_port_data(self):
        sample = mock_port_shape()
        view = sample["port_view"]
        for key in ("state_info", "speed_info", "flow_info", "trunk_info", "selState"):
            # A standalone label table is outside the reviewed data object,
            # even if its name also occurs inside all_info.
            extra = {key: ["synthetic"]}
            self.reject(json.dumps({**sample, **extra}).encode(), args=BUILD)
            self.reject(json.dumps({**sample, "port_view": {**view, **extra}}).encode(),
                        args=BUILD)
        for name, kind in (("trunk_info", "string[9]"), ("selState", "int[24]"),
                           ("speed_info", "string[8]")):
            altered = mock_port_shape()
            altered["port_view"]["all_info"][1] = [name, kind]
            self.reject(json.dumps(altered).encode(), args=BUILD)
        for fragment in (b'var sample = new Array("synthetic");', b'incJs("synthetic.js");'):
            self.reject(fragment + PORTS)
            self.reject(json.dumps(sample).encode() + fragment, args=BUILD)

    def test_build_ports_require_exact_shape(self):
        sample = mock_port_shape()
        data = json.dumps(sample).encode()
        for before, after in (
            (b'"port_view":', b'"port_view":{},"port_view":'),
            (b'"max_port_num":', b'"max_port_num":8,"max_port_num":'),
            (b'GET', b'POST'), (b'.htm', b'.htm?synthetic'),
            (b'PortSetting', b'PortStatistics'), (b'PortSetting', b'%50ortSetting'),
            (b'"var"', b'"let"'), (b'unquoted', b'quoted'), (b'"[]"', b'"new Array()"'),
            (b'"var"', b'"var;synthetic()"'), (b'"var"', br'"v\u0061r"'),
            (b': 8', b': 9'), (b': 8', b': 8.0'), (b': 8', b': "8"'),
            (b'[0, 0]', b'[-0, 0]'), (b'[0, 0]', b'[0.0, 0]'),
            (b'[0, 0]', b'[false, false]'), (b'[0, 0]', b'[0, null]'),
            (b'[0, 0]', b'[0, 1]'), (b'[0, 0]', b'[0]'),
            (b'"all_info":', b'"pkts":[],"all_info":'),
            (b'int[10]', b'int[8]'), (b'int[10]', b'bool[10]'),
            (b'"int[10]"', b'[1,1,1,1,1,1,1,1,0,0]'), (b'fc_cfg', b'fc_act'),
            (b'trunk_info', b'vlan'), (b'71093', b'71094'),
        ):
            self.assertIn(before, data)
            self.reject(data.replace(before, after, 1), args=BUILD)
        section = sample["port_view"]
        fields = section["all_info"]
        for bad in (fields[::-1], fields + fields[:1], fields[:-1], dict(fields), None):
            self.reject(json.dumps({**sample, "port_view": {**section, "all_info": bad}}).encode(),
                        args=BUILD)
        for key in section:
            incomplete = section.copy()
            del incomplete[key]
            self.reject(json.dumps({**sample, "port_view": incomplete}).encode(), args=BUILD)
        for extra in (mock_form(), mock_system_shape(), {"statistics": {}}, {"token": "synthetic"}):
            self.reject(json.dumps({**sample, **extra}).encode(), args=BUILD)

    def test_build_system_rejects_unreviewed_content(self):
        sample = mock_system_shape()
        fields = sample["info_ds"]
        for bad in (None, {}, [], fields[1:], fields[::-1], fields + fields[:1],
                    fields[:-1] + [fields[0]], dict(fields),
                    fields + [["hidden", "string[1]"]], fields + [["cookie", "string[1]"]]):
            self.reject(json.dumps({**sample, "info_ds": bad}).encode(), args=BUILD)
        for i, (name, _) in enumerate(fields):
            for entry in ([name, ["synthetic"]], [name, "string[1]", "synthetic"],
                          [name, "number[1]"], [name + "%00", "string[1]"],
                          [name, "string[]"], [name, "string[0]"], [name, "string[2]"]):
                changed = fields.copy()
                changed[i] = entry
                self.reject(json.dumps({**sample, "info_ds": changed}).encode(), args=BUILD)
        data = json.dumps(sample).encode()
        for bad in (data.replace(b'"info_ds":', b'"info_ds":[],"info_ds":'),
                    data.replace(b"descriStr", br"descri\u0053tr"),
                    data.replace(b"string[1]", b"c3ludGhldGlj", 1),
                    data.replace(b"71093", b"71094"),
                    json.dumps({**sample, **mock_form()}).encode()):
            self.reject(bad, args=BUILD)

    def test_build_rejects_unreviewed_data(self):
        data = json.dumps(mock_form()).encode()
        for field, altered in (
            (b'"model":', b'"model":"hidden","model":'),
            (b'"form":', b'"token":"synthetic","form":'),
            (b'"method":', b'"method":"POST","method":'),
            (b'"names":', b'"password":"synthetic","names":'),
            (b'"username", ', b''),
            (b'"username"', b'"password"'),
            (b'"username"', b'"username","token"'),
            (b'"username"', br'"user\u006eame"'),
            (b'71093', b'71094'), (b'V6.0', b'V6.1'),
            (b'/logon.cgi', b'/logon.cgi?synthetic'), (b'POST', b'GET'),
            (b'logon.cgi', b'%6cogon.cgi'), (b'logon.cgi', b'c3ludGhldGlj'),
        ):
            self.assertIn(field, data)
            self.reject(data.replace(field, altered, 1), args=BUILD)
        for bad in (b"", b"null", b"[]", b"[" * 1500 + b"]" * 1500, b" " * 4096 + data,
                    data + data, data[:-1], data + b"\xff", SYSTEM, PORTS, STATS,
                    b'<form action="/logon.cgi">', b"Set-Cookie: synthetic"):
            self.reject(bad, args=BUILD)

    def test_build_only_allows_reviewed_metadata(self):
        for key in ("cookie", "authkey", "serial", "ipStr", "macStr", "hostname",
                    "descriStr", "vlan", "trunk_info", "timestamp", "hidden", "value"):
            for scope in (None, "form"):
                sample = mock_form()
                target = sample if scope is None else sample[scope]
                target[key] = "synthetic"
                self.reject(json.dumps(sample).encode(), args=BUILD)
        for key in ("method", "action", "names"):
            sample = mock_form()
            del sample["form"][key]
            self.reject(json.dumps(sample).encode(), args=BUILD)
        for bad in (None, False, 0, {}, [], "username", ["logon", "password", None]):
            sample = mock_form()
            sample["form"]["names"] = bad
            self.reject(json.dumps(sample).encode(), args=BUILD)

    def test_unknown_and_duplicate_fields(self):
        self.reject(SYSTEM.replace(b'"macStr":', b'"macStr":["' + MAC + b'"],"macStr":'))
        self.reject(PORTS.replace(b"var all_info", b"var max_port_num = 8;\nvar all_info"))
        for name in (b"macStr", b"macstr", b"descriStr", b"token", b"serial", b"ipStr",
                     b"vlan", b"timestamp", b"hostname", b"authkey", b"password"):
            self.reject(SYSTEM.replace(b"{", b'{"' + name + b'":["synthetic"],'))
        self.reject(PORTS.replace(b'"spd_cfg"', b'"state"'))
        self.reject(PORTS.replace(b"{", b'{"trunk_info":[1],'))
        self.reject(STATS.replace(b"{", b'{"pkts":[],'))
        self.reject(STATS + STATS)

    def test_secrets_and_encodings_never_echo(self):
        for extra in (b" synthetic-token", b"%73ynthetic", b"c3ludGhldGlj",
                      br"\u0073ynthetic", b"&#115;", b"\x00", b"\xff"):
            self.reject(SYSTEM.replace(MAC, MAC + extra))
        self.reject(SYSTEM.replace(b"macStr", br"mac\u0053tr"))
        self.reject(PORTS.replace(b'"down"', br'"d\u006fwn"'))
        self.reject(PORTS.replace(b"\n  ", b"\x0b"))
        self.reject(b"Set-Cookie: H_P_SSID=synthetic\n" + SYSTEM)
        self.reject(SYSTEM + b'<input type="hidden" value="synthetic">')

    def test_no_html_auth_or_expressions(self):
        for page in SAMPLES.glob("*.htm"):
            self.reject(page.read_bytes())
        self.reject(PORTS + b"alert(1)")
        self.reject(SYSTEM.replace(b'["synthetic-v1"]', b"[getVersion()]"))
        self.reject(b"/* synthetic */" + SYSTEM)

    def test_missing_and_malformed(self):
        for data in (b"", PORTS.replace(b"{", b"{" + b" " * 4096), SYSTEM[:-2],
                     SYSTEM.replace(MAC, b""),
                     SYSTEM.replace(MAC, b"03" + MAC[2:]), SYSTEM.replace(MAC, b"00:00:00:00:00:00"),
                     SYSTEM.replace(b'["synthetic-v1"]', b"[]"),
                     PORTS.replace(b" = 8;", b" = 9;"), PORTS.replace(b"true,", b"", 1),
                     PORTS.replace(b"true,", b"null,", 1), PORTS.replace(b"true,", b"false,", 1),
                     PORTS.replace(b"[1,1", b"[5,1"), PORTS.replace(b"[6,", b"[0,"),
                     STATS.replace(b"null,", b""), STATS.replace(b"null", b"false"),
                     STATS.replace(b"13", b"18446744073709551616"),
                     STATS.replace(b"13", b"-1"), STATS.replace(b"13", b"1e2")):
            self.reject(data)


if __name__ == "__main__":
    unittest.main()
