# Test for binary, unary, boolean and comparison elements

# We get data from a function that also records it to the buffer,
# so we can keep track of what has been evaluated.
def get_(x):
    global buf
    if len(buf) > 0:
        buf += ', '
    buf += str(x)
    return x

# Short-circuiting boolean expressions
buf = ''
bool_result = get_(10) > get_(9) and get_(200) < get_(100) and get_(5) >= get_(-5)
print(buf)
#test: 10, 9, 200, 100
#event: get,13,14,13,32,bool,True
#event: get,13,37,13,58,bool,False
# Only the evaluated parts are included in the final event.
#event: get,13,14,13,58,bool,False

buf = ''
bool_result = get_(14) > get_(12) or get_('something')
print(buf)
#test: 14, 12

# Boolean order of evaluation.
buf = ''
result1 = get_(True) or get_(False) and get_(78) + 100 \
          > -177
print(buf)
#test: True
#event: get,28,10,28,20,bool,True
buf = ''
result2 = ((get_(True) or
            get_(False)) \
           and get_(80) <= get_(85) == get_(85))
print(buf)
#test: True, 80, 85, 85
#event: get,34,11,36,47,bool,True

# Short-circuiting comparator expressions.
buf = ''
if (get_(-6)
        > get_(-8) <         \
        get_(1)):
    print(buf)
#test: -6, -8, 1
#event: if,43,0,45,16
#event: get,43,4,45,15,bool,True

buf = ''
if not (get_(-6) > get_(-5) < get_(1)):
    print(buf)
#test: -6, -5
#event: if,52,0,52,38
#event: get,52,8,52,27,bool,False
