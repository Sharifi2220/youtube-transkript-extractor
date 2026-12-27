import unittest
from experiments.gfn_screen import screen, small_prime


class TestScreen(unittest.TestCase):
    def test_exact_against_brute_force(self):
        for n in range(1, 6):
            result = screen(n, 2, 60, 30)
            e = 1 << n
            qs = [2*e*t+1 for t in range(1, 31) if small_prime(2*e*t+1)]
            expected = []
            for b in range(2, 122, 2):
                N = b**e+1
                if all(N == q or N % q for q in qs):
                    expected.append(b)
            self.assertEqual(result["survivors_unproven"], expected)
            for b,q in result["composite_factors"].items():
                self.assertEqual((b**e+1) % q, 0)
                self.assertLess(q,b**e+1)

    def test_prime_itself_is_not_eliminated(self):
        self.assertIn(2, screen(1, 2, 1, 10)["survivors_unproven"])

    def test_invalid_input(self):
        with self.assertRaises(ValueError):
            screen(0, 2, 1, 10)


if __name__ == "__main__":
    unittest.main()
