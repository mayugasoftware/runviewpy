import src.formulas as formulas


def analyze_projectile_impact(mass, velocity, impact_radius):
    energy = formulas.calculate_kinetic_energy(mass, velocity)
    area = formulas.calculate_circle_area(impact_radius)

    if area == 0:
        return 0

    energy_density = energy / area
    return {
        "total_joules"   : round(energy, 2),
        "impact_area": round(area, 2),
        "intensity": round(energy_density, 2)
    }


# --- New Functions ---

def analyze_thermal_expansion(initial_temp_c, final_temp_c, pressure_force):
    """
    Calculates temperature change in Kelvin and links it
    to pressure logic.
    """
    temp1 = formulas.celsius_to_kelvin(initial_temp_c)
    temp2 = formulas.celsius_to_kelvin(final_temp_c)
    temp_delta = temp2 - temp1

    # Arbitrary area for pressure calculation
    pressure = formulas.calculate_pressure(pressure_force, 1.5)

    return {
        "temp_delta_k": round(temp_delta, 2),
        "pressure_pascal": round(pressure, 2),
        "is_heating": temp_delta > 0
    }