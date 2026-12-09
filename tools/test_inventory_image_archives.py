"""邏輯圖片容器的分卷邊界與抽取計畫回歸。"""

import json
import struct
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from extract_ega_assets import direct, extract_family, extract_town_maps, mask_pair
from inventory_image_archives import fixed_record_contract, is_candidate, logical_archive_contract


class LogicalArchiveContractTest(unittest.TestCase):
    def test_final_volume_payload_must_reach_sentinel(self):
        for final_length in (2, 3, 4):
            with self.subTest(final_length=final_length):
                header = struct.pack("<13H", 1, 0, 0, 0, 0, 1, final_length, 0, 0, 0, 26, 0, 3)
                files = {"PROBE.0": header + b"A", "PROBE.1": b"BCD"}
                contract = logical_archive_contract("PROBE", files)
                self.assertEqual(contract["count"], 2)
                self.assertEqual(contract["all_payload_bounds_valid"], final_length == 3)

    def test_single_volume_can_have_editor_workspace_tail(self):
        header = struct.pack("<11H", 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 22)
        contract = logical_archive_contract("PROBE", {"PROBE.0": header + b"A" + b"tail"})
        self.assertTrue(contract["all_payload_bounds_valid"])
        self.assertEqual(contract["volumes"][0]["trailing_bytes_after_indexed_payloads"], 4)

    def test_inventory_distinguishes_steeds_archive_from_saved_portraits(self):
        self.assertTrue(is_candidate("Knights-of-legend/steeds.0"))
        self.assertTrue(is_candidate("Knights-of-legend/STEEDPIC"))
        self.assertIsNone(fixed_record_contract("STEEDS.0", bytes(0x2F80)))
        self.assertEqual(fixed_record_contract("STEEDPIC", bytes(0x2F80))["record_count"], 16)
        self.assertFalse(is_candidate("Knights-of-legend/TOWN0.0"))

    def test_production_extraction_rejects_short_final_payload_before_reading_plan(self):
        header = struct.pack("<13H", 1, 0, 0, 0, 0, 1, 2, 0, 0, 0, 26, 0, 3)
        files = {"PROBE.0": header + b"A", "PROBE.1": b"BCD"}
        with self.assertRaisesRegex(SystemExit, "PROBE archive contract 不符"):
            extract_family({"root": "PROBE"}, files, Path(), Path(), {})

    def test_direct_plan_must_cover_distinct_valid_source_indexes(self):
        header = struct.pack("<12H", 2, 0, 0, 0, 0, 1, 0, 0, 0, 0, 24, 25)
        files = {"Knights-of-legend/PROBE.0": header + b"AB"}
        family = direct("PROBE", 2, "probe.json")
        with tempfile.TemporaryDirectory() as work:
            repo = Path(work)
            for indexes, diagnostic in (((0,), "缺少索引"), ((0, 0), "索引重複"),
                                        ((0, -1), "索引不符"), ((0, True), "索引不符")):
                records = [{"image_index": index} for index in indexes]
                with self.subTest(indexes=indexes), patch("extract_ega_assets.load_probe", return_value=(records, {})):
                    with self.assertRaisesRegex(SystemExit, diagnostic):
                        extract_family(family, files, repo, repo / "staging", {})

    def test_mask_pair_checks_physical_payload_indexes(self):
        header = struct.pack("<12H", 2, 0, 0, 0, 0, 1, 0, 0, 0, 0, 24, 25)
        files = {"Knights-of-legend/PROBE.0": header + b"AB"}
        family = mask_pair("PROBE", 2, "probe.json", "group")
        with tempfile.TemporaryDirectory() as work:
            repo = Path(work)
            for color, mask, diagnostic in ((0, -1, "索引不符"), (0, 0, "索引重複"),
                                            (1, 0, "彩圖／遮罩配對索引不符")):
                records = [{"group": 0, "color_image_index": color, "mask_image_index": mask}]
                with self.subTest(color=color, mask=mask), patch("extract_ega_assets.load_probe", return_value=(records, {})):
                    with self.assertRaisesRegex(SystemExit, diagnostic):
                        extract_family(family, files, repo, repo / "staging", {})

    def test_town_map_plan_rejects_missing_and_duplicate_towns_before_decoding(self):
        with tempfile.TemporaryDirectory() as work:
            repo = Path(work)
            probe = repo / "docs/re/town-map-ega-visual-probe.json"
            probe.parent.mkdir(parents=True)
            for towns, diagnostic in ((range(7), "缺少索引"), ((*range(8), 0), "索引重複")):
                probe.write_text(json.dumps({"records": [{"town_index": i} for i in towns]}))
                with self.subTest(towns=towns), self.assertRaisesRegex(SystemExit, diagnostic):
                    extract_town_maps({}, repo, repo / "staging")


if __name__ == "__main__":
    unittest.main()
