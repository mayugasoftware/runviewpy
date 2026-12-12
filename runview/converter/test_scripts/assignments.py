# Regular, augmented and annotated assignments to different kinds of targets.

class MyObj:

    def get_attr(self, attr):
        print('Getting attribute: %s' % attr)
        return object.__getattribute__(self, attr)

    def __setattr__(self, attr, value):
        print('Setting attribute %s to %s' % (attr, value))
        object.__setattr__(self, attr, value)

# Verify that the content of the target doesn't get evaluated before or after the assignment.
x = MyObj()
x.name = 'test'
#test: Setting attribute name to test
#event: set,14,0,14,6

# Verify that the object expression is evaluated.
def get_my_obj():
    print("Getting MyObj")
    return MyObj()
get_my_obj().data = "valid"
#test: Getting MyObj
#test: Setting attribute data to valid
#event: set,22,0,22,17

# Complex structures as assignment targets.
x.v1, [(x.v2, [x.v3, x.v4], x.v5), (x.v6, x.v7)] = 1, [(2, \
                                                           [3, 4], 5),
                                                                       (6, 7)]
#test: Setting attribute v1 to 1
#test: Setting attribute v2 to 2
#test: Setting attribute v3 to 3
#test: Setting attribute v4 to 4
#test: Setting attribute v5 to 5
#test: Setting attribute v6 to 6
#test: Setting attribute v7 to 7
#event: r/set,\d\d,0,\d\d,48

# Multiple targets
x.v1 =    \
    (x.v2, [x.v3, x.v4]) = [x.v5, (x.v6)]\
    = {-4, -5, -2}, {'foo': True, 'bar': False}
#test: Setting attribute v1 to ({-5, -4, -2}, {'foo': True, 'bar': False})
#test: Setting attribute v2 to {-5, -4, -2}
#test: Setting attribute v3 to foo
#test: Setting attribute v4 to bar
#test: Setting attribute v5 to {-5, -4, -2}
#test: Setting attribute v6 to {'foo': True, 'bar': False}
#event: set,41,0,41,4
#event: set,42,4,42,24
#event: set,42,27,42,41

# Starred expression in targets.
a, b, *c, d, e = (42, -34, -5, 211, -334, -4, 0, -11, 100, 54)
print((a, b, c, d, e))
#test: (42, -34, [-5, 211, -334, -4, 0, -11], 100, 54)
#event: set,55,0,55,14

# Evaluation breaks down before the assignment is complete.
try:
    x.new_var = not_exist
except:
    pass
# No expected outputs because new_var is not set.

x.arr = [1, 2, 3]
try:
    x.get_attr('arr')[4], x.get_attr('arr').arr[1] = [5, -4]
except:
    pass
#test: Setting attribute arr to [1, 2, 3]
#test: Getting attribute: arr
# Only one get from x.arr because the 2nd target doesn't get evaluated.
print('Subscript')
try:
    x.get_attr('arr')[4][x.get_attr('arr').arr[1]] = 3.33j
except:
    pass
#test: Subscript
#test: Getting attribute: arr
# Only one get from x.arr because the slice doesn't get evaluated.

# Annotated assignment.
def get_int():
    print('Getting int')
    return int

x: get_int() = 7
# get_int() should not be called
# Set event does not include annotation.
#event: set,89,0,89,1

# One assignment changing the assigned value of another.
var = -55
def get_value(value):
    global var
    var = 43
    return value
a, b = get_value(-23), var
print([a, b])
#test: [-23, 43]

# One assignment changing the target of another.
lst = [10, 20]
i = 0
# Multi-target unpacking assignment
((i, lst[i])) =               \
    1, 99
print(i, lst)
#test: 1 [10, 99]

