# Test for correct conversion of string literals.

# ASCII codes for quotes
s_ord = 39
d_ord = 34

print("'12 'ab'''")
#test: '12 'ab'''

print('"12#"ab"""')
#test: "12#"ab"""

print('the great \'escape\'')
#test: the great 'escape'

print("the great \"escape\"")
#test: the great "escape"

print("one-" 'two''-three')
#test: one-two-three

s = "'multi"\
"line'"\
' string'
print(s)
#test: 'multiline' string

s_triple = '''# string # with
#hash
characters#''' # Has hash characters
print(s_triple)
#test: # string # with
#test: #hash
#test: characters#

s = 'back\\slash: \'\\\''
print(s)
#test: back\slash: '\'

# Triple quotes

print('''s's''' """d"d""")
#test: s'sd"d

s = '''escape: \', no escape: ', escape: \''''
print(s)
#test: escape: ', no escape: ', escape: '

# Bytes
print(b'\"\'bytes\'"')
#test: b'"\'bytes\'"'

print(b"\"\'bytes'\"")
#test: b'"\'bytes\'"'

print(b'"multi'\
               b"""line"!"""
       )
#test: b'"multiline"!'

# Raw strings
s = r'"back\slash with r"'
print(s)
#test: "back\slash with r"


