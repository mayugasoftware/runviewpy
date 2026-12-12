import sys
sys.path.insert(0, 'C:\\Users\\yigal\\AppData\\Local\\Temp\\TestScripts1707080898\\001')
import recorder____scripts___
import builtins as builtins____scripts___
scope_id____scripts___ = recorder____scripts___.get_scope_id()
class MyObj:
    scope_id____scripts___ = recorder____scripts___.get_scope_id()
    def get_attr(self, attr):
        scope_id____scripts___ = recorder____scripts___.get_scope_id()
        recorder____scripts___.record_event('get', loc=('assignments.py', 5, 8, 5, 13), include_value=True, value=print)
        recorder____scripts___.record_event('get', loc=('assignments.py', 5, 40, 5, 44), include_value=True, value=attr)
        temp____scripts____0 = 'Getting attribute: %s' % attr
        recorder____scripts___.record_event('get', loc=('assignments.py', 5, 14, 5, 44), include_value=True, value=temp____scripts____0)
        recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 5, 8, 5, 45))
        temp____scripts____1 = print(temp____scripts____0)
        recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____1)
        temp____scripts____1
        recorder____scripts___.record_event('get', loc=('assignments.py', 6, 15, 6, 21), include_value=True, value=object)
        temp____scripts____2 = object.__getattribute__
        recorder____scripts___.record_event('get', loc=('assignments.py', 6, 15, 6, 38), include_value=True, value=temp____scripts____2)
        recorder____scripts___.record_event('get', loc=('assignments.py', 6, 39, 6, 43), include_value=True, value=self)
        recorder____scripts___.record_event('get', loc=('assignments.py', 6, 45, 6, 49), include_value=True, value=attr)
        recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 6, 15, 6, 50))
        temp____scripts____3 = temp____scripts____2(self, attr)
        recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____3)
        recorder____scripts___.record_event('return', loc=('assignments.py', 6, 8, 6, 50))
        return temp____scripts____3
    recorder____scripts___.record_event('func_def', loc=('assignments.py', 4, 4, 4, 28))
    def __setattr__(self, attr, value):
        scope_id____scripts___ = recorder____scripts___.get_scope_id()
        recorder____scripts___.record_event('get', loc=('assignments.py', 9, 8, 9, 13), include_value=True, value=print)
        recorder____scripts___.record_event('get', loc=('assignments.py', 9, 46, 9, 50), include_value=True, value=attr)
        recorder____scripts___.record_event('get', loc=('assignments.py', 9, 52, 9, 57), include_value=True, value=value)
        temp____scripts____4 = 'Setting attribute %s to %s' % (attr, value)
        recorder____scripts___.record_event('get', loc=('assignments.py', 9, 14, 9, 58), include_value=True, value=temp____scripts____4)
        recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 9, 8, 9, 59))
        temp____scripts____5 = print(temp____scripts____4)
        recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____5)
        temp____scripts____5
        recorder____scripts___.record_event('get', loc=('assignments.py', 10, 8, 10, 14), include_value=True, value=object)
        temp____scripts____6 = object.__setattr__
        recorder____scripts___.record_event('get', loc=('assignments.py', 10, 8, 10, 26), include_value=True, value=temp____scripts____6)
        recorder____scripts___.record_event('get', loc=('assignments.py', 10, 27, 10, 31), include_value=True, value=self)
        recorder____scripts___.record_event('get', loc=('assignments.py', 10, 33, 10, 37), include_value=True, value=attr)
        recorder____scripts___.record_event('get', loc=('assignments.py', 10, 39, 10, 44), include_value=True, value=value)
        recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 10, 8, 10, 45))
        temp____scripts____7 = temp____scripts____6(self, attr, value)
        recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____7)
        temp____scripts____7
    recorder____scripts___.record_event('func_def', loc=('assignments.py', 8, 4, 8, 38))
recorder____scripts___.record_event('class_def', loc=('assignments.py', 2, 0, 2, 11))
recorder____scripts___.record_event('get', loc=('assignments.py', 13, 4, 13, 9), include_value=True, value=MyObj)
recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 13, 4, 13, 11))
temp____scripts____8 = MyObj()
recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____8)
x = temp____scripts____8
recorder____scripts___.record_event('set', loc=('assignments.py', 13, 0, 13, 1))
recorder____scripts___.record_event('get', loc=('assignments.py', 14, 0, 14, 1), include_value=True, value=x)
x.name = 'test'
recorder____scripts___.record_event('set', loc=('assignments.py', 14, 0, 14, 6))
def get_my_obj():
    scope_id____scripts___ = recorder____scripts___.get_scope_id()
    recorder____scripts___.record_event('get', loc=('assignments.py', 20, 4, 20, 9), include_value=True, value=print)
    recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 20, 4, 20, 26))
    temp____scripts____9 = print('Getting MyObj')
    recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____9)
    temp____scripts____9
    recorder____scripts___.record_event('get', loc=('assignments.py', 21, 11, 21, 16), include_value=True, value=MyObj)
    recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 21, 11, 21, 18))
    temp____scripts____10 = MyObj()
    recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____10)
    recorder____scripts___.record_event('return', loc=('assignments.py', 21, 4, 21, 18))
    return temp____scripts____10
recorder____scripts___.record_event('func_def', loc=('assignments.py', 19, 0, 19, 16))
recorder____scripts___.record_event('get', loc=('assignments.py', 22, 0, 22, 10), include_value=True, value=get_my_obj)
recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 22, 0, 22, 12))
temp____scripts____11 = get_my_obj()
recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____11)
temp____scripts____11.data = 'valid'
recorder____scripts___.record_event('set', loc=('assignments.py', 22, 0, 22, 17))
def temp____scripts____12():
    recorder____scripts___.record_event('get', loc=('assignments.py', 28, 0, 28, 1), include_value=True, value=x)
    return x
def temp____scripts____13():
    recorder____scripts___.record_event('get', loc=('assignments.py', 28, 8, 28, 9), include_value=True, value=x)
    return x
def temp____scripts____14():
    recorder____scripts___.record_event('get', loc=('assignments.py', 28, 15, 28, 16), include_value=True, value=x)
    return x
def temp____scripts____15():
    recorder____scripts___.record_event('get', loc=('assignments.py', 28, 21, 28, 22), include_value=True, value=x)
    return x
def temp____scripts____16():
    recorder____scripts___.record_event('get', loc=('assignments.py', 28, 28, 28, 29), include_value=True, value=x)
    return x
def temp____scripts____17():
    recorder____scripts___.record_event('get', loc=('assignments.py', 28, 36, 28, 37), include_value=True, value=x)
    return x
def temp____scripts____18():
    recorder____scripts___.record_event('get', loc=('assignments.py', 28, 42, 28, 43), include_value=True, value=x)
    return x
(temp____scripts____12().v1, [(temp____scripts____13().v2, [temp____scripts____14().v3, temp____scripts____15().v4], temp____scripts____16().v5), (temp____scripts____17().v6, temp____scripts____18().v7)]) = (1, [(2, [3, 4], 5), (6, 7)])
recorder____scripts___.record_event('set', loc=('assignments.py', 28, 0, 28, 48))
recorder____scripts___.record_event('get', loc=('assignments.py', 41, 0, 41, 1), include_value=True, value=x)
def temp____scripts____19():
    recorder____scripts___.record_event('get', loc=('assignments.py', 42, 5, 42, 6), include_value=True, value=x)
    return x
def temp____scripts____20():
    recorder____scripts___.record_event('get', loc=('assignments.py', 42, 12, 42, 13), include_value=True, value=x)
    return x
def temp____scripts____21():
    recorder____scripts___.record_event('get', loc=('assignments.py', 42, 18, 42, 19), include_value=True, value=x)
    return x
def temp____scripts____22():
    recorder____scripts___.record_event('get', loc=('assignments.py', 42, 28, 42, 29), include_value=True, value=x)
    return x
def temp____scripts____23():
    recorder____scripts___.record_event('get', loc=('assignments.py', 42, 35, 42, 36), include_value=True, value=x)
    return x
x.v1 = (temp____scripts____19().v2, [temp____scripts____20().v3, temp____scripts____21().v4]) = [temp____scripts____22().v5, temp____scripts____23().v6] = ({-4, -5, -2}, {'foo': True, 'bar': False})
recorder____scripts___.record_event('set', loc=('assignments.py', 41, 0, 41, 4))
recorder____scripts___.record_event('set', loc=('assignments.py', 42, 4, 42, 24))
recorder____scripts___.record_event('set', loc=('assignments.py', 42, 27, 42, 41))
(a, b, *c, d, e) = (42, -34, -5, 211, -334, -4, 0, -11, 100, 54)
recorder____scripts___.record_event('set', loc=('assignments.py', 55, 0, 55, 14))
recorder____scripts___.record_event('get', loc=('assignments.py', 56, 0, 56, 5), include_value=True, value=print)
recorder____scripts___.record_event('get', loc=('assignments.py', 56, 7, 56, 8), include_value=True, value=a)
recorder____scripts___.record_event('get', loc=('assignments.py', 56, 10, 56, 11), include_value=True, value=b)
recorder____scripts___.record_event('get', loc=('assignments.py', 56, 13, 56, 14), include_value=True, value=c)
recorder____scripts___.record_event('get', loc=('assignments.py', 56, 16, 56, 17), include_value=True, value=d)
recorder____scripts___.record_event('get', loc=('assignments.py', 56, 19, 56, 20), include_value=True, value=e)
recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 56, 0, 56, 22))
temp____scripts____24 = print((a, b, c, d, e))
recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____24)
temp____scripts____24
try:
    recorder____scripts___.record_event('try', loc=('assignments.py', 61, 0, 61, 3))
    recorder____scripts___.record_event('get', loc=('assignments.py', 62, 16, 62, 25), include_value=True, value=not_exist)
    recorder____scripts___.record_event('get', loc=('assignments.py', 62, 4, 62, 5), include_value=True, value=x)
    x.new_var = not_exist
    recorder____scripts___.record_event('set', loc=('assignments.py', 62, 4, 62, 13))
except:
    recorder____scripts___.record_event('except', loc=('assignments.py', 63, 0, 63, 6))
    recorder____scripts___.record_event('pass', loc=('assignments.py', 64, 4, 64, 8))
    pass
recorder____scripts___.record_event('get', loc=('assignments.py', 67, 0, 67, 1), include_value=True, value=x)
x.arr = [1, 2, 3]
recorder____scripts___.record_event('set', loc=('assignments.py', 67, 0, 67, 5))
try:
    recorder____scripts___.record_event('try', loc=('assignments.py', 68, 0, 68, 3))
    def temp____scripts____25():
        recorder____scripts___.record_event('get', loc=('assignments.py', 69, 4, 69, 5), include_value=True, value=x)
        temp____scripts____26 = x.get_attr
        recorder____scripts___.record_event('get', loc=('assignments.py', 69, 4, 69, 14), include_value=True, value=temp____scripts____26)
        recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 69, 4, 69, 21))
        temp____scripts____27 = temp____scripts____26('arr')
        recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____27)
        return temp____scripts____27
    def temp____scripts____28():
        recorder____scripts___.record_event('get', loc=('assignments.py', 69, 26, 69, 27), include_value=True, value=x)
        temp____scripts____29 = x.get_attr
        recorder____scripts___.record_event('get', loc=('assignments.py', 69, 26, 69, 36), include_value=True, value=temp____scripts____29)
        recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 69, 26, 69, 43))
        temp____scripts____30 = temp____scripts____29('arr')
        recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____30)
        temp____scripts____31 = temp____scripts____30.arr
        recorder____scripts___.record_event('get', loc=('assignments.py', 69, 26, 69, 47), include_value=True, value=temp____scripts____31)
        return temp____scripts____31
    (temp____scripts____25()[4], temp____scripts____28()[1]) = [5, -4]
    recorder____scripts___.record_event('set', loc=('assignments.py', 69, 4, 69, 50))
except:
    recorder____scripts___.record_event('except', loc=('assignments.py', 70, 0, 70, 6))
    recorder____scripts___.record_event('pass', loc=('assignments.py', 71, 4, 71, 8))
    pass
recorder____scripts___.record_event('get', loc=('assignments.py', 75, 0, 75, 5), include_value=True, value=print)
recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 75, 0, 75, 18))
temp____scripts____32 = print('Subscript')
recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____32)
temp____scripts____32
try:
    recorder____scripts___.record_event('try', loc=('assignments.py', 76, 0, 76, 3))
    recorder____scripts___.record_event('get', loc=('assignments.py', 77, 4, 77, 5), include_value=True, value=x)
    temp____scripts____33 = x.get_attr
    recorder____scripts___.record_event('get', loc=('assignments.py', 77, 4, 77, 14), include_value=True, value=temp____scripts____33)
    recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 77, 4, 77, 21))
    temp____scripts____34 = temp____scripts____33('arr')
    recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____34)
    temp____scripts____35 = temp____scripts____34[4]
    recorder____scripts___.record_event('get', loc=('assignments.py', 77, 4, 77, 24), include_value=True, value=temp____scripts____35)
    recorder____scripts___.record_event('get', loc=('assignments.py', 77, 25, 77, 26), include_value=True, value=x)
    temp____scripts____36 = x.get_attr
    recorder____scripts___.record_event('get', loc=('assignments.py', 77, 25, 77, 35), include_value=True, value=temp____scripts____36)
    recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 77, 25, 77, 42))
    temp____scripts____37 = temp____scripts____36('arr')
    recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____37)
    temp____scripts____38 = temp____scripts____37.arr
    recorder____scripts___.record_event('get', loc=('assignments.py', 77, 25, 77, 46), include_value=True, value=temp____scripts____38)
    temp____scripts____39 = temp____scripts____38[1]
    recorder____scripts___.record_event('get', loc=('assignments.py', 77, 25, 77, 49), include_value=True, value=temp____scripts____39)
    temp____scripts____35[temp____scripts____39] = 3.33j
    recorder____scripts___.record_event('set', loc=('assignments.py', 77, 4, 77, 50))
except:
    recorder____scripts___.record_event('except', loc=('assignments.py', 78, 0, 78, 6))
    recorder____scripts___.record_event('pass', loc=('assignments.py', 79, 4, 79, 8))
    pass
def get_int():
    scope_id____scripts___ = recorder____scripts___.get_scope_id()
    recorder____scripts___.record_event('get', loc=('assignments.py', 86, 4, 86, 9), include_value=True, value=print)
    recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 86, 4, 86, 24))
    temp____scripts____40 = print('Getting int')
    recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____40)
    temp____scripts____40
    recorder____scripts___.record_event('get', loc=('assignments.py', 87, 11, 87, 14), include_value=True, value=int)
    recorder____scripts___.record_event('return', loc=('assignments.py', 87, 4, 87, 14))
    return int
recorder____scripts___.record_event('func_def', loc=('assignments.py', 85, 0, 85, 13))
x: get_int() = 7
recorder____scripts___.record_event('set', loc=('assignments.py', 89, 0, 89, 1))
var = -55
recorder____scripts___.record_event('set', loc=('assignments.py', 95, 0, 95, 3))
def get_value(value):
    scope_id____scripts___ = recorder____scripts___.get_scope_id()
    global var
    recorder____scripts___.record_event('global', loc=('assignments.py', 97, 4, 97, 14))
    var = 43
    recorder____scripts___.record_event('set', loc=('assignments.py', 98, 4, 98, 7))
    recorder____scripts___.record_event('get', loc=('assignments.py', 99, 11, 99, 16), include_value=True, value=value)
    recorder____scripts___.record_event('return', loc=('assignments.py', 99, 4, 99, 16))
    return value
recorder____scripts___.record_event('func_def', loc=('assignments.py', 96, 0, 96, 20))
recorder____scripts___.record_event('get', loc=('assignments.py', 100, 7, 100, 16), include_value=True, value=get_value)
recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 100, 7, 100, 21))
temp____scripts____41 = get_value(-23)
recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____41)
recorder____scripts___.record_event('get', loc=('assignments.py', 100, 23, 100, 26), include_value=True, value=var)
(a, b) = (temp____scripts____41, var)
recorder____scripts___.record_event('set', loc=('assignments.py', 100, 0, 100, 4))
recorder____scripts___.record_event('get', loc=('assignments.py', 101, 0, 101, 5), include_value=True, value=print)
recorder____scripts___.record_event('get', loc=('assignments.py', 101, 7, 101, 8), include_value=True, value=a)
recorder____scripts___.record_event('get', loc=('assignments.py', 101, 10, 101, 11), include_value=True, value=b)
recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 101, 0, 101, 13))
temp____scripts____42 = print([a, b])
recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____42)
temp____scripts____42
lst = [10, 20]
recorder____scripts___.record_event('set', loc=('assignments.py', 105, 0, 105, 3))
i = 0
recorder____scripts___.record_event('set', loc=('assignments.py', 106, 0, 106, 1))
def temp____scripts____43():
    recorder____scripts___.record_event('get', loc=('assignments.py', 108, 5, 108, 8), include_value=True, value=lst)
    return lst
def temp____scripts____44():
    recorder____scripts___.record_event('get', loc=('assignments.py', 108, 9, 108, 10), include_value=True, value=i)
    return i
(i, temp____scripts____43()[temp____scripts____44()]) = (1, 99)
recorder____scripts___.record_event('set', loc=('assignments.py', 108, 0, 108, 13))
recorder____scripts___.record_event('get', loc=('assignments.py', 110, 0, 110, 5), include_value=True, value=print)
recorder____scripts___.record_event('get', loc=('assignments.py', 110, 6, 110, 7), include_value=True, value=i)
recorder____scripts___.record_event('get', loc=('assignments.py', 110, 9, 110, 12), include_value=True, value=lst)
recorder____scripts___.record_event('call', call_id=scope_id____scripts___, loc=('assignments.py', 110, 0, 110, 13))
temp____scripts____45 = print(i, lst)
recorder____scripts___.record_event('post', call_id=scope_id____scripts___, include_value=True, value=temp____scripts____45)
temp____scripts____45
