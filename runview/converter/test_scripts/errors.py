# Error handling functionality: try, catch, assert, raise

import math

# Helper to record which objects are being evaluated
def get_exception_obj(obj):
    print("Getting exception obj: %s" % obj)
    return obj

# Standard try-except workflow
try:
    x = math.atan(14.10142)
    if x / 0 > 1.5:
        print('Should not be here!')
except get_exception_obj(ValueError):
    print('Should not be here!')
except get_exception_obj(TypeError):
    print('Should not be here!')
except get_exception_obj(ZeroDivisionError):
    print('Caught ZeroDivisionError!')
except:
    print('Should not be here!')
else:
    print('Should not be here!')
finally:
    print('Finally!')
#test: Getting exception obj: <class 'ValueError'>
#test: Getting exception obj: <class 'TypeError'>
#test: Getting exception obj: <class 'ZeroDivisionError'>
#test: Caught ZeroDivisionError!
#test: Finally!
#event: try,10,0,10,3
#event: except,18,0,18,43

try:
    x = math.atan(14.10142)
    if x  > 1.5:
        raise get_exception_obj(ValueError)('x is too big!')
except get_exception_obj(TypeError):
    print('Should not be here!')
except get_exception_obj(ZeroDivisionError):
    print('Should not be here!')
except:
    print('Caught ValueError!')
finally:
    print('Finally!')
#test: Getting exception obj: <class 'ValueError'>
#test: Getting exception obj: <class 'TypeError'>
#test: Getting exception obj: <class 'ZeroDivisionError'>
#test: Caught ValueError!
#test: Finally!

# Exception in exception
try:
    try:
        comp = 14 > 13 > 15
        if not comp:
            raise get_exception_obj(ValueError)('comp is false!')
    except get_exception_obj(ValueError) as v:
        print("Caught ValueError: %s" % v)
        # This should cause a TypeError
        exc *= 2
    except get_exception_obj(TypeError) as t:
        print('Should not catch exceptions from exceptions!')
    finally:
        print('Finally!')
except:
    pass
# Check that assigned except targets are released.
try:
    v
except:
    print("v doesn't exist")
try:
    t
except:
    print("t doesn't exist")
#test: Getting exception obj: <class 'ValueError'>
#test: Getting exception obj: <class 'ValueError'>
#test: Caught ValueError: comp is false!
#test: Finally!
#test: v doesn't exist
#test: t doesn't exist
#event: r/raise,\d\d,12,\d\d,65

# try ending peacefully
try:
    print('Executing try body')
except get_exception_obj(ValueError):
    print('Should not be here!')
else:
    print('Executing else')
#test: Executing try body
#test: Executing else

# except* (exception groups and single exceptions)
v = 5
try:
    sq = math.sqrt(324)
    if sq  < 19:
        raise get_exception_obj(ValueError)('sq is too big!')
except* get_exception_obj(TypeError):
    print('Should not be here!')
except* get_exception_obj(ZeroDivisionError):\
    print('Should not be here!')
except* get_exception_obj(ValueError) as v:
    print('Caught ValueError: %s' % v.exceptions)
finally:
    print('Finally!')
try:
    v
except:
    print("v doesn't exist")
#test: Getting exception obj: <class 'ValueError'>
#test: Getting exception obj: <class 'TypeError'>
#test: Getting exception obj: <class 'ZeroDivisionError'>
#test: Getting exception obj: <class 'ValueError'>
#test: Caught ValueError: sq is too big!
#test: Finally!
#test: v doesn't exist
#event: r/except,\d\d\d,0,\d\d\d,42

v = 5
try:
    try:
        x = math.atan(14.10142)
        if x  > 1.5: \
            raise get_exception_obj(ExceptionGroup("group",
                [get_exception_obj(ValueError)('x is too big!'),
                 get_exception_obj(FileNotFoundError)('File not found!'),
                 get_exception_obj(ValueError)('x is really too big!')]))

    except* get_exception_obj(TypeError):
        print('Should not be here!')
    except* get_exception_obj(ZeroDivisionError):
        print('Should not be here!')
    except* get_exception_obj(ValueError) as v:
        print('Caught two ValueErrors: %s' % str(v.exceptions))
    finally:
        print('Finally!')
except BaseException as f:# get_exception_obj(FileNotFoundError) as f:
    print('Caught FileNotFoundError in group: %s' % f)
try:
    v
except:
    print("v doesn't exist")
try:
    f
except:
    print("f doesn't exist")

#test: Getting exception obj: <class 'ValueError'>
#test: Getting exception obj: <class 'FileNotFoundError'>
#test: Getting exception obj: <class 'ValueError'>
#test: Getting exception obj: group (3 sub-exceptions)
#test: Getting exception obj: <class 'TypeError'>
#test: Getting exception obj: <class 'ZeroDivisionError'>
#test: Getting exception obj: <class 'ValueError'>
#test: Caught two ValueErrors: (ValueError('x is too big!'), ValueError('x is really too big!'))
#test: Finally!
#test: Caught FileNotFoundError in group: group (1 sub-exception)
#test: v doesn't exist
#test: f doesn't exist

# try ending peacefully
try:
    print('Executing starred try body')
except* get_exception_obj(ValueError):
    print('Should not be here!')
except* get_exception_obj(ExceptionGroup("group",
                [get_exception_obj(ValueError)(), get_exception_obj(FileNotFoundError)()])):
    print('Should not be here!')
else:
    print('Executing else')
#test: Executing starred try body
#test: Executing else

# Assert: Message should not be evaluated if the assertion passes.
def get_msg():
    print('Getting assert message')
    return 'assert message'
assert 1 + 1 == 2, get_msg()
# No expected output here, since get_msg is not called.
#event: r/assert,\d\d\d,0,\d\d\d,28
try:
    assert 1 + 1 == 3, get_msg()
except:
    pass
#test: Getting assert message

# Try with no except.
try:
    print('try no except')
finally:
    print('Finally no except')
#test: try no except
#test: Finally no except