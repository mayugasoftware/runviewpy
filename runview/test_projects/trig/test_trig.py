import cmath
import math
import unittest
from trig import TrigonometricCalculator


class TestAdvancedTrigonometricCalculator(unittest.TestCase):

    def setUp(self):
        self.calc = TrigonometricCalculator()

    def test_conversions(self):
        self.assertAlmostEqual(self.calc.to_radians(180), math.pi)
        self.assertAlmostEqual(self.calc.to_degrees(math.pi), 180.0)

    def test_basic_and_inverse_trig(self):
        self.assertAlmostEqual(self.calc.sin(90, in_degrees=True), 1.0)
        self.assertAlmostEqual(self.calc.cos(0, in_degrees=True), 1.0)
        self.assertAlmostEqual(self.calc.tan(45, in_degrees=True), 1.0)

        self.assertAlmostEqual(
            self.calc.asin(1.0, return_in_degrees=True), 90.0
        )
        self.assertAlmostEqual(self.calc.acos(1.0, return_in_degrees=True), 0.0)
        self.assertAlmostEqual(
            self.calc.atan(1.0, return_in_degrees=True), 45.0
        )

        with self.assertRaises(ValueError):
            self.calc.asin(1.5)
        with self.assertRaises(ValueError):
            self.calc.acos(-1.5)

    def test_reciprocal_functions_with_tolerance(self):
        self.assertAlmostEqual(self.calc.sec(0, in_degrees=True), 1.0)
        self.assertAlmostEqual(self.calc.csc(90, in_degrees=True), 1.0)
        self.assertAlmostEqual(self.calc.cot(45, in_degrees=True), 1.0)

        # Test tolerance-checked zero divisions
        with self.assertRaises(ValueError):
            self.calc.sec(90, in_degrees=True)  # cos(90) is ~0
        with self.assertRaises(ValueError):
            self.calc.csc(0, in_degrees=True)  # sin(0) is 0
        with self.assertRaises(ValueError):
            self.calc.cot(180, in_degrees=True)  # sin(180) is ~0

    def test_complex_trigonometry(self):
        z = complex(1.0, 2.0)
        expected_sin = (
            cmath.exp(complex(0, 1) * z) - cmath.exp(-complex(0, 1) * z)
        ) / (2 * complex(0, 1))
        expected_cos = (
            cmath.exp(complex(0, 1) * z) + cmath.exp(-complex(0, 1) * z)
        ) / 2

        self.assertAlmostEqual(self.calc.complex_sin(z), expected_sin)
        self.assertAlmostEqual(self.calc.complex_cos(z), expected_cos)

    def test_rotate_point_3d(self):
        point = (1.0, 0.0, 0.0)
        # Rotate 90 degrees around Z axis: (1, 0, 0) -> (0, 1, 0)
        rotated_z = self.calc.rotate_point_3d(
            point, 90, axis="z", in_degrees=True
        )
        self.assertAlmostEqual(rotated_z[0], 0.0)
        self.assertAlmostEqual(rotated_z[1], 1.0)
        self.assertAlmostEqual(rotated_z[2], 0.0)

        # Rotate 90 degrees around Y axis: (1, 0, 0) -> (0, 0, -1)
        rotated_y = self.calc.rotate_point_3d(
            point, 90, axis="y", in_degrees=True
        )
        self.assertAlmostEqual(rotated_y[0], 0.0)
        self.assertAlmostEqual(rotated_y[1], 0.0)
        self.assertAlmostEqual(rotated_y[2], -1.0)

        with self.assertRaises(ValueError):
            self.calc.rotate_point_3d(point, 90, axis="invalid")

    def test_calculate_initial_bearing(self):
        # NYC to London bearing check
        bearing = self.calc.calculate_initial_bearing(
            40.7128, -74.0060, 51.5074, -0.1278
        )
        # Expected initial bearing is roughly 51.3 degrees
        self.assertTrue(50.0 < bearing < 53.0)

    def test_taylor_series_approximations(self):
        x = 1.0
        # Test sine Taylor approximation against math.sin
        approx_s = self.calc.taylor_sin(x, terms=12)
        self.assertAlmostEqual(approx_s, math.sin(x), places=6)

        # Test cosine Taylor approximation against math.cos
        approx_c = self.calc.taylor_cos(x, terms=12)
        self.assertAlmostEqual(approx_c, math.cos(x), places=6)


if __name__ == "__main__":
    unittest.main()