import cmath
import math


class TrigonometricCalculator:
    """An advanced scientific calculator incorporating complex number trigonometry,

    3D rotation transformations, spherical navigation algorithms, and
    numerical series approximations.
    """

    def to_radians(self, degrees):
        """Converts an angle from degrees to radians."""
        return math.radians(degrees)

    def to_degrees(self, radians):
        """Converts an angle from radians to degrees."""
        return math.degrees(radians)

    def sin(self, angle, in_degrees=False):
        rad = self.to_radians(angle) if in_degrees else angle
        return math.sin(rad)

    def cos(self, angle, in_degrees=False):
        rad = self.to_radians(angle) if in_degrees else angle
        return math.cos(rad)

    def tan(self, angle, in_degrees=False):
        rad = self.to_radians(angle) if in_degrees else angle
        return math.tan(rad)

    def asin(self, value, return_in_degrees=False):
        if not (-1 <= value <= 1):
            raise ValueError("Arcsine input must be between -1 and 1 inclusive.")
        rad = math.asin(value)
        return self.to_degrees(rad) if return_in_degrees else rad

    def acos(self, value, return_in_degrees=False):
        if not (-1 <= value <= 1):
            raise ValueError("Arccosine input must be between -1 and 1 inclusive.")
        rad = math.acos(value)
        return self.to_degrees(rad) if return_in_degrees else rad

    def atan(self, value, return_in_degrees=False):
        rad = math.atan(value)
        return self.to_degrees(rad) if return_in_degrees else rad

    # --- Reciprocal & Tolerance-Checked Functions ---

    def sec(self, angle, in_degrees=False):
        c = self.cos(angle, in_degrees)
        if abs(c) < 1e-12:
            raise ValueError("Secant is undefined when cosine is zero.")
        return 1.0 / c

    def csc(self, angle, in_degrees=False):
        s = self.sin(angle, in_degrees)
        if abs(s) < 1e-12:
            raise ValueError("Cosecant is undefined when sine is zero.")
        return 1.0 / s

    def cot(self, angle, in_degrees=False):
        s = self.sin(angle, in_degrees)
        if abs(s) < 1e-12:
            raise ValueError("Cotangent is undefined when sine is zero.")
        return self.cos(angle, in_degrees) / s

    # --- Complex Number Trigonometry ---

    def complex_sin(self, z):
        """Calculates the sine of a complex number z using Euler's formula:

        sin(z) = (e^(i*z) - e^(-i*z)) / (2*i)
        """
        i = complex(0, 1)
        return (cmath.exp(i * z) - cmath.exp(-i * z)) / (2 * i)

    def complex_cos(self, z):
        """Calculates the cosine of a complex number z using Euler's formula:

        cos(z) = (e^(i*z) + e^(-i*z)) / 2
        """
        i = complex(0, 1)
        return (cmath.exp(i * z) + cmath.exp(-i * z)) / 2

    # --- 3D Spatial Transformations (Rotation Matrices) ---

    def rotate_point_3d(self, point, angle, axis="z", in_degrees=True):
        """Rotates a 3D point (x, y, z) around the specified coordinate axis

        ('x', 'y', or 'z') by a given angle.
        """
        x, y, z = point
        rad = self.to_radians(angle) if in_degrees else angle
        s = math.sin(rad)
        c = math.cos(rad)

        axis_lower = axis.lower()
        if axis_lower == "x":
            new_y = y * c - z * s
            new_z = y * s + z * c
            return (x, new_y, new_z)
        elif axis_lower == "y":
            new_x = x * c + z * s
            new_z = -x * s + z * c
            return (new_x, y, new_z)
        elif axis_lower == "z":
            new_x = x * c - y * s
            new_y = x * s + y * c
            return (new_x, new_y, z)
        else:
            raise ValueError("Rotation axis must be 'x', 'y', or 'z'.")

    # --- Advanced Spherical Navigation (Great-Circle Bearing) ---

    def calculate_initial_bearing(self, lat1, lon1, lat2, lon2):
        """Calculates the initial forward bearing (azimuth) from geographic

        point 1 to point 2 on a sphere, returning degrees from North (0-360).
        """
        phi1 = self.to_radians(lat1)
        phi2 = self.to_radians(lat2)
        delta_lambda = self.to_radians(lon2 - lon1)

        y = math.sin(delta_lambda) * math.cos(phi2)
        x = math.cos(phi1) * math.sin(phi2) - math.sin(phi1) * math.cos(
            phi2
        ) * math.cos(delta_lambda)

        bearing_rad = math.atan2(y, x)
        bearing_deg = self.to_degrees(bearing_rad)

        # Normalize to [0, 360)
        return (bearing_deg + 360) % 360

    # --- Numerical Methods (Taylor Series Expansions) ---

    def taylor_sin(self, x, terms=12):
        """Approximates sin(x) using the Maclaurin (Taylor) polynomial series expansion

        up to the specified number of terms.
        """
        approx = 0.0
        for n in range(terms):
            coef = ((-1) ** n) / math.factorial(2 * n + 1)
            approx += coef * (x ** (2 * n + 1))
        return approx

    def taylor_cos(self, x, terms=12):
        """Approximates cos(x) using the Maclaurin (Taylor) polynomial series expansion

        up to the specified number of terms.
        """
        approx = 0.0
        for n in range(terms):
            coef = ((-1) ** n) / math.factorial(2 * n)
            approx += coef * (x ** (2 * n))
        return approx