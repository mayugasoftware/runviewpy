# Function calls: verify correct scoping and events.

# Calculate factorial recursively.
def factorial(n):
    print('n: %d' % n)
    if n <= 1:
        return 1
    return n * factorial(n - 1)
print(factorial(4))
#test: n: 4
#test: n: 3
#test: n: 2
#test: n: 1
#test: 24
#event: call,0,8,6,8,18
#event: call,1,7,15,7,31
#event: call,2,7,15,7,31
#event: call,3,7,15,7,31
#event: post,3,int,1
#event: post,2,int,2
#event: post,1,int,6
#event: post,0,int,24

# Recursion with some instances not returning.
def wrong_factorial(n):
    if n <= 1:
        print('n: %d' % n)
        return 1
    if n % 2 == 0:
        raise ValueError()
    try:
        print('n: %d' % n)
        return n * wrong_factorial(n -   1)
    except:
        print('%d is Even!' % (n - 1))
        return n * wrong_factorial(n - 2)
print(wrong_factorial(7 \
        ))
#test: n: 7
#test: 6 is Even!
#test: n: 5
#test: 4 is Even!
#test: n: 3
#test: 2 is Even!
#test: n: 1
#test: 105
# Call ID inside the function starts at 5
# There are 2 calls in each scope, and the failed calls add 1 to the call ID.
#
#event: call,0,36,6,37,9
#event: call,5,32,19,32,43
#event: raise,29,8,29,26
#event: call,5,35,19,35,41
#event: call,7,32,19,32,43
#event: raise,29,8,29,26
#event: call,7,35,19,35,41
#event: call,9,32,19,32,43
#event: raise,29,8,29,26
#event: call,9,35,19,35,41
#event: post,9,int,1
#event: post,7,int,3
#event: post,5,int,15
#event: post,0,int,105


