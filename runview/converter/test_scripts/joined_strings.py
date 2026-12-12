# f-strings test

first = 'Joe'
last = "O'Joe"
print(f'{first} {last}')
#test: Joe O'Joe

s =\
       f"O'Joe"
print(s)
#test: O'Joe

print(f'"{first} {last}"')
#test: "Joe O'Joe"

f_char = 'f'
s = f'ab'f'cd'\
f'e' f'{f_char}' \
           'gh'  \
     f'ij'
print(s)
#test: abcdefghij

# Nested f-strings
x = 100
print(f'Value of x {f'{f'is {x}'}'}')
#test: Value of x is 100

print(f'x: {
  x 
} is the value')
#test: x: 100 is the value

print(f'value of x: {x
+4
}')
#test: value of x: 104

print(f'value of x: {x // 
                     2}')
#test: value of x: 50

# Quote characters in string.
print(f"Lots of 'quotes' in our {'formatted ' 'string'}")
#test: Lots of 'quotes' in our formatted string

# Self-documenting expressions.
def f(n):
    return n ** 2
print(f'function value in list: { [f (3)]  =}')
#test: function value in list:  [f (3)]  =[9]

# Concatenating a mix of quote types.
x = 'I am x'
print(f'"x: ", ' f"x is '{x}'")
#test: "x: ", x is 'I am x'
