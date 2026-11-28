import math

a = 98
b = -398

result = a + b
newPos = result % 100
rounds = abs(result / 100)
is_in_range = result in range(100)

count = math.floor(rounds)

print(f"a: {a}, b: {b}")
print(f"Result {result}")
print(f"NewPos {newPos}")
print(f"Count {rounds} {count}")
print(f"In range {is_in_range}")
