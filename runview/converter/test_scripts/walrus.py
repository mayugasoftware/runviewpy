# Walrus operator ( := ): Assignment and retrieval in the same operation.

def get_value(value):
    print("Getting: %s" % value)
    return value

y = -3
if (get_value(x := get_value(-4))) and (x == y):
    print("Equal!")
#test: Getting: -4
#test: Getting: -4

if (get_value(x := get_value(-3))) and (x == y):
    print("Equal!")
print("x is %s" % x)
#test: Getting: -3
#test: Getting: -3
#test: Equal!
#test: x is -3

if get_value(v1 := get_value(10)) > (v2 := get_value(11)) < (v3 := get_value(12)):
    print('Should not be here!')
print("v1 is %s" % x)
print("v2 is %s" % x)
print("v3 is defined: %s" % ('v3' in locals()))
#test: Getting: 10
#test: Getting: 10
#test: Getting: 11
#test: v1 is -3
#test: v2 is -3
#test: v3 is defined: False


