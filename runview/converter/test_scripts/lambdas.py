users = [(3, "Orange"), (1, "Apple"), (5, "Watermelon"), (2, "Banana"), (4, "Pear")]
sorted_users = sorted(users, key=lambda user: user[1])
print(sorted_users)
#test: [(1, 'Apple'), (2, 'Banana'), (3, 'Orange'), (4, 'Pear'), (5, 'Watermelon')]

# Nested lambdas
multiplier = lambda x: lambda y: x * y
double = multiplier(2)
triple = multiplier(3)
print(double(7))
print(triple(8))
#test: 14
#test: 24

# Lambda with a complicated expression (set comprehension).
process_payroll = lambda employees: [
    {
        "name": emp["name"].upper(),
        "total_pay": (
            round(emp["hours"] * emp["rate"] * 1.1)
            if emp["hours"] > 40
            else (emp["hours"] * emp["rate"])
        ),
        "tier": "Overtime" if emp["hours"] > 40 else "Standard",
    }
    for emp in employees
]
records = [
    {"name": "alice", "hours": 45, "rate": 30},
    {"name": "bob", "hours": 35, "rate": 25},
]
results = process_payroll(records)
print(results)
#test: [{'name': 'ALICE', 'total_pay': 1485, 'tier': 'Overtime'}, {'name': 'BOB', 'total_pay': 875, 'tier': 'Standard'}]
#event: get,15,18,26,1
