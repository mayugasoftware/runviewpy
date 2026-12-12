# Match / case statements

class Values:
    class Inner():
        one = 1
        two = 2
    data = {'one': 1, 'two': 2, 'three': 3, 'four': 4, 'five': 5,
            'int': int, 'float': float, 'str': str, 'bool': bool, 'inner': Inner()}
    def __getattr__(self, attr):
        print('Getting %s' % attr)
        return self.data[attr]
values = Values()

var = 4
match var:
    case v:
        print('v is %s!' % v)
#test: v is 4!

match var:
    case values.one:
        print('Should not be here!')
    case 5:
        print('Should not be here!')
    case v:
        print('Match at v!')
#test: Getting one
#test: Match at v!

# Test short-circuiting behavior:
# Should not evaluate five because match already found at four.
match var:
    case values.two | values.three | values.four | values.five if values.one == 1:
        print('Match at or!')
    case _:
        print('Should not be here!')
#test: Getting two
#test: Getting three
#test: Getting four
#test: Getting one
#test: Match at or!

match var:
    case values.float():
        print('Should not be here!')
    case complex():
        print('Should not be here!')
    case values.int():
        print('Match at int!')
#test: Getting float
#test: Getting int
#test: Match at int!

var = [6, [5, 3], (8, 2)]
match var:
    case (6, [5, 3], [8, 1]):
        print('Should not be here!')
    case (6, [values.five, 3], [8, (x, y)]):
        print('Should not be here!')
    case [[6, 5], 3, (8, 2)]: # right numbers, wrong structure
        print('Should not be here!')
    case 6, [values.five, values.three], [8, values.inner.two]:
        print('Sequence match!')
#test: Getting five
#test: Getting five
#test: Getting three
#test: Getting inner
#test: Sequence match!

var = [4, [5, 3], (8, 2), 9, 9, (4, 2)]
match var:
    case values.four, x, *y:
        print(x)
        print(y)
#test: Getting four
#test: [5, 3]
#test: [(8, 2), 9, 9, (4, 2)]

# Match inside a class body.
class Cls:
    match var:
        case int():
            print('Should not be here!')
        case x, *y, [values.four, values.two]:
            print(x)
            print(y)
#test: Getting four
#test: Getting two
#test: 4
#test: [[5, 3], (8, 2), 9, 9]

