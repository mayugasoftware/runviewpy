# For, while, continue, break

# Shadow builtins, iter and next to verify that they are replaced with unique names in the converted code.
builtins = None
iter = None
next = None

class Iterator:

    def __init__(self, items):
        print('Setting up iterator')
        self.items = items
        self.index = 0

    def __iter__(self):
        while self.index < len(self.items):
            print('Getting element at index %d: %s' % (self.index, self.items[self.index]))
            yield self.items[self.index]
            self.index += 1

class MyObj:
    counter = 0
    v1 = None
    v2 = None

    def __setattr__(self, name, value):
        if name != 'counter':
            print('Setting attribute %s to %s' % (name, value))
        object.__setattr__(self, name, value)

obj = MyObj()
def get_obj():
    obj.counter += 1
    print('Getting object reference: %d' % obj.counter)
    return obj

# Order: evaluate iterator, get an item from the iterator if exists, evaluate loop variables.
for get_obj().v1, get_obj().v2 in Iterator((
        ['A', 'B'], ['C', 'D'], ('E', 'F'))):
    pass
else:
    print('else body')
#test: Setting up iterator
#test: Getting element at index 0: ['A', 'B']
#test: Getting object reference: 1
#test: Setting attribute v1 to A
#test: Getting object reference: 2
#test: Setting attribute v2 to B
#test: Getting element at index 1: ['C', 'D']
#test: Getting object reference: 3
#test: Setting attribute v1 to C
#test: Getting object reference: 4
#test: Setting attribute v2 to D
#test: Getting element at index 2: ('E', 'F')
#test: Getting object reference: 5
#test: Setting attribute v1 to E
#test: Getting object reference: 6
#test: Setting attribute v2 to F
#test: else body
#event: for,37,0,38,44
#event: call,0,37,34,38,44

# With list as target
for [get_obj().v1, get_obj().v2] in [[400, -400]]:
    pass
#test: Getting object reference: 7
#test: Setting attribute v1 to 400
#test: Getting object reference: 8
#test: Setting attribute v2 to -400
#event: call,0,63,5,63,14

# Starred target
for first, *middle, last in [[1, 2, 3, 4, 5], [6, 7, 8, 9]]:
    print(first, middle, last)
#test: 1 [2, 3, 4] 5
#test: 6 [7, 8] 9

# continue and break behavior
buf = ''
for i in [1,2,3,4,5,6,7,8,9,10,11,12]:
    if i == 10:
        break
    if i >= 3 and i < 5:
        continue
    buf += str(i)
else:
    print('should not get here!')
print(buf)
#test: 1256789
#event: r/break,\d\d,8,\d\d,13

# Basic while + else
num = 10
def get_ref():
    print('while test, num = %d' % num)
    if num > 0:
        return [0, True]
    return [0, False]

while get_ref()[1]:
    num -= 4
else:
    print('Finished!')
#test: while test, num = 10
#test: while test, num = 6
#test: while test, num = 2
#test: while test, num = -2
#test: Finished!
#event: while,99,0,99,18
#event: get,99,6,99,13

num = 8
while \
        True:
    if not get_ref()[1]:
        break
    num -= 4
else:
    print('Should not get here!')
#test: while test, num = 8
#test: while test, num = 4
#test: while test, num = 0
#event: while,112,0,113,12