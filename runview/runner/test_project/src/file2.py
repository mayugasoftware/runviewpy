import sys
import os
sys.path.append(os.path.join(os.path.dirname(__file__), '..'))
import recorder__run_
scope_id__run_ = recorder__run_.get_scope_id()
def factorial(n):
    scope_id__run_ = recorder__run_.get_scope_id()
    recorder__run_.record_event('get', loc=('function_calls.py', 4, 4, 4, 9), include_value=True, value=print)
    recorder__run_.record_event('get', loc=('function_calls.py', 4, 20, 4, 21), include_value=True, value=n)
    temp____scripts____0 = 'n: %d' % n
    recorder__run_.record_event('get', loc=('function_calls.py', 4, 10, 4, 21), include_value=True, value=temp____scripts____0)
    recorder__run_.record_event('call', call_id=scope_id__run_, loc=('function_calls.py', 4, 4, 4, 22))
    temp____scripts____1 = print(temp____scripts____0)
    recorder__run_.record_event('post', call_id=scope_id__run_, include_value=True, value=temp____scripts____1)
    temp____scripts____1
    recorder__run_.record_event('if', loc=('function_calls.py', 5, 4, 5, 13))
    recorder__run_.record_event('get', loc=('function_calls.py', 5, 7, 5, 8), include_value=True, value=n)
    temp____scripts____2 = n <= 1
    recorder__run_.record_event('get', loc=('function_calls.py', 5, 7, 5, 13), include_value=True, value=temp____scripts____2)
    if temp____scripts____2:
        recorder__run_.record_event('return', loc=('function_calls.py', 6, 8, 6, 16))
        return 1
    recorder__run_.record_event('get', loc=('function_calls.py', 7, 11, 7, 12), include_value=True, value=n)
    recorder__run_.record_event('get', loc=('function_calls.py', 7, 15, 7, 24), include_value=True, value=factorial)
    recorder__run_.record_event('get', loc=('function_calls.py', 7, 25, 7, 26), include_value=True, value=n)
    temp____scripts____3 = n - 1
    recorder__run_.record_event('get', loc=('function_calls.py', 7, 25, 7, 30), include_value=True, value=temp____scripts____3)
    recorder__run_.record_event('call', call_id=scope_id__run_, loc=('function_calls.py', 7, 15, 7, 31))
    temp____scripts____4 = factorial(temp____scripts____3)
    recorder__run_.record_event('post', call_id=scope_id__run_, include_value=True, value=temp____scripts____4)
    temp____scripts____5 = n * temp____scripts____4
    recorder__run_.record_event('get', loc=('function_calls.py', 7, 11, 7, 31), include_value=True, value=temp____scripts____5)
    recorder__run_.record_event('return', loc=('function_calls.py', 7, 4, 7, 31))
    return temp____scripts____5
recorder__run_.record_event('func_def', loc=('function_calls.py', 3, 0, 3, 16))
recorder__run_.record_event('get', loc=('function_calls.py', 8, 0, 8, 5), include_value=True, value=print)
recorder__run_.record_event('get', loc=('function_calls.py', 8, 6, 8, 15), include_value=True, value=factorial)
recorder__run_.record_event('call', call_id=scope_id__run_, loc=('function_calls.py', 8, 6, 8, 18))
temp____scripts____6 = factorial(4)
recorder__run_.record_event('post', call_id=scope_id__run_, include_value=True, value=temp____scripts____6)
recorder__run_.record_event('call', call_id=scope_id__run_, loc=('function_calls.py', 8, 0, 8, 19))
temp____scripts____7 = print(temp____scripts____6)
recorder__run_.record_event('post', call_id=scope_id__run_, include_value=True, value=temp____scripts____7)
temp____scripts____7
print('Message inside file2.py')