# Code to record events during Python script testing.

import os

output_dir = 

scope_id = -1
def get_scope_id():
    global scope_id
    scope_id += 1
    return scope_id

def get_output_file():
    return os.path.join(output_dir, 'recorder_output.txt')

def record_event(event_type, *, loc=None, call_id=None, include_value=False, value=None):
    event_str = event_type

    if call_id is not None:
        event_str += ',%d' % call_id

    if loc is not None:
        event_str += ",%d,%d,%d,%d" % (loc[1], loc[2], loc[3], loc[4])

    if include_value:
        value_type, value_str = get_value_strings(value)
        event_str += ",%s,%s" % (value_type, value_str)

    with open(get_output_file(), 'a') as fid:
        fid.write(event_str + '\n')

float_types = ('float', 'float64', 'float32', 'float16')

def get_value_strings(value):
    # Convert the value to a writable string if possible, otherwise indicate "value not included".
    value_type = type(value).__name__
    # Create strings to represent data type and value. For now, we only output values for  primitive data types.

    if value_type in float_types:
        value_str = str(round(float(value), 6)) 
    else:
        value_str = str(value)

    return value_type, value_str
