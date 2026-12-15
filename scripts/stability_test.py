"""Negative evidence tests. No fixture represents a completed workload."""
import unittest

from stability import uptime_samples


class EvidenceChecks(unittest.TestCase):
    pair = ["elapsed=300.1 process=0 rss=4096 fds=4 cpu=0.089%",
            "elapsed=300.1 process=1 rss=8192 fds=3 cpu=0.100%"]
    baseline = ["elapsed=0.0 process=daemon rss=4096 fds=4",
                "elapsed=0.0 process=worker rss=8192 fds=3"]

    def test_partial(self):
        self.assertEqual(uptime_samples(self.pair, False, False)["0"]["rss_max"], 4096)
        self.assertEqual(uptime_samples(self.baseline, True, False)["worker"]["fds_last"], 3)

    def test_reject_early_success(self):
        for network, rows in ((True, self.baseline), (False, self.pair)):
            with self.assertRaises(ValueError):
                uptime_samples(rows, network, True)

    def test_reject_invalid_sequence(self):
        for invalid in (self.pair[::-1], self.pair[:1] * 2, self.baseline,
                        [self.pair[0].replace("4096", "0")],
                        self.pair + [self.pair[0].replace("300.1", "86400.0")],
                        self.pair + [self.pair[0].replace("300.1", "1.0")],
                        [self.pair[0], self.pair[1].replace("300.1", "350.1")]):
            with self.assertRaises(ValueError):
                uptime_samples(invalid, False, False)

    def test_reject_outage_without_baseline(self):
        with self.assertRaises(ValueError):
            uptime_samples(["PASS managed VLESS, SSH reconnection, carrier loss for 32.5s, "
                            "child refusal and automatic dual HTTPS recovery in 1.2s"], True, False)


if __name__ == "__main__":
    unittest.main()
