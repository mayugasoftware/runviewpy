# list, set and dict comprehensions and generator expressions.

# 2d list comprehension
matrix = [
    [1, 2, 3],
    [4, 5, 6],    \
    [7, 8, 9]
]
lst = [item for row in matrix for item in row # comment
       if item !=  \
       5]
print(lst)
#test: [1, 2, 3, 4, 6, 7, 8, 9]

# Three separate iterables
colors = ['r', 'b']
sizes = ['S', "M"]
pics = ["dog", "cat"]

# Set comprehension using three variables (c, s, f)
unique_items = {
    (c, s, f)
    for c in colors
    for s in sizes
    for f in pics \
    if not ((c == "r") and (not ((s != "S")))) # Optional filter condition
}
print(sorted(unique_items))
#test: [('b', 'M', 'cat'), ('b', 'M', 'dog'), ('b', 'S', 'cat'), ('b', 'S', 'dog'), ('r', 'M', 'cat'), ('r', 'M', 'dog')]
#event: get,21,5,21,6
#event: get,21,8,21,9
#event: get,21,11,21,12
#event: get,20,15,26,1

# Change the iterator during the comprehension.
# Verifies that the ordering of capturing the elements is correct.
def get_val(src, i):
    if i < len(src) - 2:
        src[i + 1] = src[i]
    return src[i]
src = [42, 233, 27, -78, 88]
d = {i: get_val(src, i) for i in range(len(src))}
print(d)
#test: {0: 42, 1: 42, 2: 42, 3: 42, 4: 88}
#event: get,41,5,41,6
#event: r/call,\d,41,8,41,23
#event: get,41,4,41,49,dict
gen = (get_val(src, i) for i in range(len(src)))
print([i for i in gen])
#test: [42, 42, 42, 42, 88]

# Mixed types, making sure no collection is trying to access another collection's scope.
mix = [-lc for lc in {sc for sc in range(7)}]
print(mix)
#test: [0, -1, -2, -3, -4, -5, -6]