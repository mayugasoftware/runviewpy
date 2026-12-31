# With statements

import contextlib

class MyContext(contextlib.nullcontext):
    def __init__(self, tag=''):
        self.tag = tag

    def __enter__(self):
        print('enter MyContext: %s' % self.tag)

    def __exit__(self, *exc):
        print('exit MyContext: %s' % self.tag)

with open('input1.txt', 'w') as fid:
    pass

with open('input2.txt', 'w') as fid:
    pass

# Tuple with a mix of assigned and unassigned context expressions,
with (
    open("input1.txt", "r") as src1,
    MyContext(tag='parens'),
    open("output1.txt", "w") as dst1,
    open("output1.txt", "w") as dst2,
    open("input1.txt", "r") as src2,
):
    print(src1 == src2)
    dst1.write('one')
    dst2.write('two')
    print('done, parens!')
#test: enter MyContext: parens
#test: False
#test: done, parens!
#test: exit MyContext: parens

# Complex expression before as.
test = False
with MyContext(tag='True branch') if test else MyContext(tag='False branch') as var:
    try:
        var
        print('assigned!')
    except:
        print('not assigned!')
#test: enter MyContext: False branch
#test: assigned!
#test: exit MyContext: False branch

test = True
with (MyContext(tag='True branch') if test else MyContext(tag='False branch') as x,
    MyContext(tag='other')):
    try:
        x
        print('assigned!')
    except:
        print('not assigned!')
#test: enter MyContext: True branch
#test: enter MyContext: other
#test: assigned!
#test: exit MyContext: other
#test: exit MyContext: True branch
