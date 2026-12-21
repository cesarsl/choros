"""Exercise the consumer comparison without rebuilding Go binaries."""
import contextlib
import csv
import io
import unittest

from internal import footprint


def sample(**values):
    stream = io.StringIO()
    columns = [key for key, _, _ in footprint.METRICS]
    writer = csv.DictWriter(stream, fieldnames=["case", *columns], restval=0)
    writer.writeheader()
    writer.writerow({"case": "geo.nearest", **values})
    stream.seek(0)
    return stream


class ReportTests(unittest.TestCase):
    def compare(self, old, new):
        with contextlib.redirect_stdout(io.StringIO()):
            return footprint.report(old, new)

    def test_threshold_and_floor_are_both_required(self):
        self.assertFalse(self.compare(sample(binary_B=100000), sample(binary_B=114999)))
        self.assertFalse(self.compare(sample(), sample(binary_B=4095)))
        self.assertTrue(self.compare(sample(binary_B=100000), sample(binary_B=115000)))

    def test_allocation_limits(self):
        failures = self.compare(sample(), sample(init_B=4096, cold_B=4096,
                                                cold_allocs=16, warm_B=16, warm_allocs=1))
        self.assertEqual(len(failures), 5)

    def test_time_is_advisory(self):
        self.assertFalse(self.compare(sample(), sample(cold_ns=2000000, warm_ns=5000)))

    def test_incomplete_reports(self):
        with self.assertRaisesRegex(ValueError, "unmatched cases"):
            self.compare(sample(), sample(case="geo"))
        with self.assertRaisesRegex(ValueError, "empty consumer report"):
            self.compare(sample(), io.StringIO())
