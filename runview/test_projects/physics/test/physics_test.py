import unittest
import src.engine as engine


class TestPhysicsLogic(unittest.TestCase):

    def test_impact_analysis_multiple_runs(self):
        """Calls analyze_projectile_impact with varying scales of data."""
        test_cases = [
            # (mass, velocity, radius, expected_joules)
            (10, 2, 5, 20.0),  # Standard run
            (8, 2, 5.5, 16.0), # Standard run
            (0, 100, 10, 0.0), # Zero mass
            (0, 80, 15, 0.0),  # Zero mass
            (2, 10, 1, 100.0), # High velocity
            (2, 12, 1, 144.0),  # High velocity
            (5, 0, 10, 0.0) ,  # Static object
            (6, 0, 9, 0.0),   # Static object  
        ]

        for mass, vel, rad, expected in test_cases:
            result = engine.analyze_projectile_impact(mass, vel, rad)
            self.assertEqual(result["total_joules"], expected)
            # Verify the link to math.pi is functioning for each radius
            self.assertGreaterEqual(result["impact_area"], 0)

    def test_thermal_logic_multiple_runs(self):
        """Calls analyze_thermal_expansion for heating, cooling, and neutral states."""
        test_scenarios = [
            (20, 50, 150, 30.0),  # Heating
            (100, 20, 300, -80.0),  # Cooling
            (25, 25, 0, 0.0)  # No change
        ]

        for t1, t2, force, expected_delta in test_scenarios:
            result = engine.analyze_thermal_expansion(t1, t2, force)
            self.assertEqual(result["temp_delta_k"], expected_delta)


if __name__ == "__main__":
    # Setting verbosity to 2 gives details for every test run
    unittest.main(verbosity=2)