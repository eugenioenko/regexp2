from unittest import TestCase

from bench import report


class ReportTest(TestCase):
    def test_alerts_only_for_significant_slowdowns_over_five_percent(self):
        rows = [
            ["", "sec/op", "CI", "sec/op", "CI", "vs base", "P"],
            ["TextMate/TSX", "100", "", "106", "", "+6.00%", "p=0.001 n=10"],
            ["TextMate/CPP", "100", "", "120", "", "~", "p=0.12 n=10"],
            ["TextMate/JSON", "100", "", "105", "", "+5.00%", "p=0.01 n=10"],
            ["TextMate/HTML", "100", "", "90", "", "-10.00%", "p=0.01 n=10"],
            ["TextMate/TypeScript", "100", "", "100", "", "~", "p=1.00 n=10"],
            ["", "B/op", "CI", "B/op", "CI", "vs base", "P"],
            ["TextMate/HTML", "100", "", "110", "", "+10.00%", "p=0.01 n=10"],
        ]
        self.assertIn("Review TSX.", report(rows, "base", "head", 10))

    def test_missing_suite_fails(self):
        with self.assertRaises(ValueError):
            report([], "base", "head", 10)
