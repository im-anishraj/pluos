import unittest

from pluos.data import decode, encode, schema
from pluos.model import BOOL, FLOAT, INT, STR, Type


class DataTests(unittest.TestCase):
    def setUp(self):
        self.tree = Type("Node")
        self.records = {
            "Node": {"name": STR, "children": Type("List", self.tree)},
            "Unused": {"code": INT},
        }

    def test_roundtrip_recursive_records(self):
        payload = '{"name":"root","children":[{"name":"🐦","children":[]}]}'
        self.assertEqual(encode(decode(payload, self.tree, self.records)), payload)

    def test_error_paths(self):
        cases = [
            ('{"children":[]}', "$.name: required field is missing"),
            ('{"name":42,"children":[]}', "$.name: expected Str"),
            ('{"name":"a","children":[{}]}', "$.children[0].name: required field is missing"),
            ('{"name":"a","children":[],"more":1}', "$: unexpected field 'more'"),
            ('{"name":1,"name":2}', "duplicate field 'name'"),
        ]
        for payload, message in cases:
            with self.subTest(payload=payload):
                with self.assertRaises(ValueError) as caught:
                    decode(payload, self.tree, self.records)
                self.assertIn(message, str(caught.exception))

    def test_exact_numeric_validation(self):
        self.assertEqual(decode("1.00", INT, {}), 1)
        self.assertEqual(decode("9.223372036854775807e18", INT, {}), 2**63 - 1)
        self.assertEqual(decode("-9223372036854775808", INT, {}), -(2**63))
        self.assertIs(type(decode("2", FLOAT, {})), float)
        for value in (
            "true",
            '"42"',
            "1.001",
            "1.000000000000000001",
            "null",
            "9223372036854775808",
            "-9223372036854775809",
        ):
            with self.subTest(value=value), self.assertRaises(ValueError):
                decode(value, INT, {})

    def test_rejected_json(self):
        for value, t in [
            ("1", BOOL),
            ("false", FLOAT),
            ("NaN", FLOAT),
            ("Infinity", FLOAT),
            ("1.0e999", FLOAT),
            (r'"\udfff"', STR),
            ("{", self.tree),
        ]:
            with self.subTest(value=value), self.assertRaises(ValueError):
                decode(value, t, self.records)

    def test_recursive_schema_omits_unreachable_records(self):
        document = schema(Type("List", self.tree), self.records)
        self.assertEqual(document["items"], {"$ref": "#/$defs/Node"})
        self.assertEqual(list(document["$defs"]), ["Node"])
        node = document["$defs"]["Node"]
        self.assertEqual(node["properties"]["children"]["items"], document["items"])
        self.assertFalse(node["additionalProperties"])
        self.assertEqual(node["required"], ["name", "children"])
        self.assertEqual(schema(INT, {})["maximum"], 2**63 - 1)
