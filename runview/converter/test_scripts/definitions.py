# Test for correct conversion of class and function definitions.

# Function with a decorator.
buf = ''

def decor1(func):
    # A decorator that does nothing, here just to validate evaluation order.
    global buf
    buf += 'running decor1, '
    return func

def get_decor1():
    global buf
    buf += 'getting decor1, '
    return decor1

def decor2(func):
    global buf
    buf += 'running decor2, '
    def wrapper_func(name):
        return 'decorated: ' + func(name)
    return wrapper_func

def get_decor2():
    global buf
    buf += 'getting decor2, '
    return decor2

def get_default_name():
    global buf
    buf += 'default, '
    return 'Bart Simpson'

def get_greeting_word():
    global buf
    return "Hello"

@get_decor1()
@get_decor2()
def say_hello(name=get_default_name()):
    return get_greeting_word() + ", "  + name

buf += say_hello('Homer Simpson')
print(buf)
# During execution decorators are evaluated top to bottom
# and executed bottom to top.
#test: getting decor1, getting decor2, default, running decor2, running decor1, decorated: Hello, Homer Simpson
#event: call,0,37,1,37,13
#event: call,0,38,1,38,13
#event: func_def,39,0,39,38

# Nested function definitions
def level1(x, y):
    def level2(a, b):
        def level3(c):
            def level4():
                return a - b + c
            return c * level4()
        return level3(a + b)
    return 16 * level2(x, y)
print(level1(-3, 10))
#test: -672
#event: r/call,\d+,59,16,59,28
#event: r/call,\d+,58,15,58,28
#event: r/call,\d+,57,23,57,31

# Multiline definition
def \
    power \
                (
                var1
                ,
                var2
                 = 2 \
    ):
        return\
 var1 ** var2

print(power(7, 3))
#test: 343
#event: func_def,67,0,74,5

# Type variables
def get_int(param):
    print('getting int: %s' % param)
    return int

def get_list():
    print('getting list')
    return list

def get_value(value):
    print('getting value: %s' % value)
    return value

def my_func[T: get_list()](x: get_int(T), y: T = get_value(15)) -> T:
    return x ** 2
# Annotations should not be evaluated.
#test: getting value: 15
# Trigger evaluation of type expressions.
my_func.__annotations__
my_func.__type_params__[0].__bound__()
#test: getting int: T
#test: getting list
#event: func_def,95,0,95,68

# Class definitions

def get_value(value):
    print('getting value: %s' % value)
    return value

class Parent:

    def __init__(self, name, age):
        self.name = name
        self.age = age

    def __init_subclass__(cls, activity='fishing'):
        cls.activity = activity

class Child(get_value(Parent),
            activity=get_value(\
                    'hiking')):

    def __init__(self, name, age):
        super().__init__(name, age)

    def get_activity(self):
        return self.activity

#test: getting value: <class '__main__.Parent'>
#test: getting value: hiking
#event: func_def,114,4,114,33
#event: func_def,118,4,118,50
#event: class_def,112,0,112,12
#event: func_def,125,4,125,33
#event: func_def,128,4,128,26
#event: class_def,121,0,123,30

c = Child('Foo', 1)
print(c.get_activity())
#test: hiking

#class with decorators
def class_decor(cls):
    print('In decorator')
    class Website:
        new_port = cls.port
        url = 'testing123'
    return Website

@class_decor
class ServerConfig:
    port = 8080

sc = ServerConfig()
print(sc.new_port)
print(sc.url)
#test: In decorator
#test: 8080
#test: testing123
