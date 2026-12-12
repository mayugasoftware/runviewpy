PI = 3.14159

def calculate_circle_area(radius):
    if radius < 0:
        raise ValueError("Radius cannot be negative")
    return PI * (radius ** 2)

def calculate_kinetic_energy(mass, velocity):
    if mass < 0:
        raise ValueError("Mass cannot be negative")
    return 0.5 * mass * (velocity ** 2)

def celsius_to_kelvin(celsius):
    """Converts Celsius to the absolute temperature scale."""
    return celsius + 273.15

def calculate_pressure(force, area):
    """Calculates Pressure (P = F/A)."""
    if area <= 0:
        return 0
    return force / area