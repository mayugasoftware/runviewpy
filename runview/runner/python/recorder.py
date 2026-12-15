# Code to record events in real time.

import sys
import os
import random
import time
import atexit

# List of events that gets populated during the run and written out at exit.
events = []

# Map from event types to numbers in order to reduce the size of output files.
event_type_codes = {'placeholder'}

# Map from filenames to numbers in order to reduce the size of output files.
event_file_codes = {'placeholder'}

# Precision for numeric values in the output. None for unlimited precision.
float_precision = 'placeholder'

# Maximum length of strings to record. Longer strings will be truncated. None for unlimited length.
str_max_chars = 'placeholder'

# Data type to capture values form in addition to primitives.
data_types = {'placeholder'}

# Maximum number of occurrences to record per event location.
max_occurrences = 'placeholder'

# Real-time scope identifier to match function calls and returns.
scope_id = -1

# Count of event occurrences per event location.
occurrence_count = {}

# Call location for each scope ID for correct pairing of post call events.
call_id_loc = {}

# Non-ASCII strings are not saved, display a warning the first time one is encountered.
non_ascii_warning_displayed = False

def get_scope_id():
    global scope_id
    scope_id += 1
    return scope_id


def get_rand_string(str_len, random_seed=None):
    if random_seed is None:
        random_seed = int(time.time() * 1e6)
    random.seed(random_seed)
    return ''.join(random.choices('0123456789abcdefghijklmnopqrstuvwxyz_', k=str_len))


# File for recording operations in real time.
found_unique = False
os.makedirs('recorder_output', exist_ok=True)
while not found_unique:
    output_file = os.path.join('recorder_output', get_rand_string(10) + '.txt')
    if not os.path.isfile(output_file):
        found_unique = True

def record_event(event_type, *, loc=None, call_id=None, include_value=False, value=None):
    # Record an event into an output text file.

    global non_ascii_warning_displayed

    if loc in occurrence_count and occurrence_count[loc] >= max_occurrences:
        if call_id is not None:
            call_id_loc[call_id] = loc
            occurrence_count[loc] = max_occurrences + 1
        return

    event_str = '%d' % event_type_codes[event_type]

    # Call ID for events before and after function calls.
    if call_id is not None:

        if loc is None:
            # If no location then it must be a post call event.
            # Get the location from the matching call event.
            post_loc = call_id_loc[call_id]
            if occurrence_count[post_loc] == max_occurrences + 1:
                return
        else:
            # This is a call event.
            call_id_loc[call_id] = loc

        event_str += ',%d' % call_id

    # Location in original source code (filename index and coordinates).
    if loc is not None:
        file_index =  event_file_codes[loc[0]]
        event_str += ',%d,%d,%d,%d,%d' % (file_index, loc[1], loc[2], loc[3], loc[4])
        if loc in occurrence_count:
            occurrence_count[loc] += 1
        else:
            occurrence_count[loc] = 1

    # If this event type includes a value, extract its type.
    # If it is one of the supported types, convert the value itself to a string and write it into the output.
    if include_value:
        try:
            value_type, value_str = populate_value_string(value, '')
        except:
            # Something went wrong when parsing the value, try a straightforward str conversion.
            value_type = type(value).__name__
            try:
                value_str = str(value)
            except:
                value_str = ''

        if str_max_chars: # Not None or 0
            if len(value_str) > str_max_chars:
                value_str = value_str[:str_max_chars] + '...'

        # Handle special characters so the string gets interpreted correctly in JS.
        value_str = (value_str.replace('\\', '\\\\').replace("'", "\\'").
                     replace('\n', '\\n').replace('\r', '\\r').replace('\t', '\\t').
                     replace('\b', '\\b').replace('\f', '\\f').replace('\v', '\\v'))

        # Handle strings that could be mistaken for a <script> tag.
        if len(value_str) >= 6:
            value_lower = value_str.lower()
            offset = 0
            while (pos := value_lower.find('script')) != -1:
                if offset == 0:
                    script_pos = []
                script_pos.append(pos + offset)
                offset += pos + 6
                value_lower = value_lower[pos + 6:]
            if offset > 0:
                offset = 0
                for pos in script_pos:
                    value_str = value_str[:pos + 3 + offset] + "'+'" + value_str[pos + 3 + offset:]
                    offset += 3

        event_str += ",'%s','%s'" % (value_type, value_str)

    events.append(event_str + '\n')


float_types = {'float', 'float64', 'float32', 'float16'}
bool_types = {'bool'}
int_types = {'int', 'int64', 'int32', 'int16', 'int8', 'uint64', 'uint32', 'uint16', 'uint8'}
str_types = {'str', 'str_'}
list_types = {'ndarray', 'Series'}
data_types = data_types | int_types | str_types | bool_types | float_types | {'bytes'}


def populate_value_string(value, value_str, in_iterator=False):
    # Get string representations of the data type and value.

    value_type = type(value).__name__

    if isinstance(value, list) or value_type in list_types:
        if len(value) == 0:
            return value_type, '[]'
        value_str += '['
        for item in value:
            _, value_str = populate_value_string(item, value_str, in_iterator=True)
            if len(value_str) > str_max_chars:
                return value_type, value_str
            value_str += ', '
        value_str  = value_str[:-2] + ']'
        return value_type, value_str

    if isinstance(value, tuple):
        if len(value) == 0:
            return value_type, '()'
        value_str += '('
        for item in value:
            _, value_str = populate_value_string(item, value_str, in_iterator=True)
            if len(value_str) > str_max_chars:
                return value_type, value_str
            value_str += ', '
        value_str  = value_str[:-2] + ')'
        return value_type, value_str

    if isinstance(value, set):
        if len(value) == 0:
            return value_type, 'Empty set'
        value_str += '{'
        for item in value:
            _, value_str = populate_value_string(item, value_str, in_iterator=True)
            if len(value_str) > str_max_chars:
                return value_type, value_str
            value_str += ', '
        value_str  = value_str[:-2] + '}'
        return value_type, value_str

    if isinstance(value, dict):
        if len(value) == 0:
            return value_type, '{}'
        value_str += '{'
        for key in value:
            _, value_str = populate_value_string(key, value_str, in_iterator=True)
            value_str += ': '
            _, value_str = populate_value_string(value[key], value_str, in_iterator=True)
            if len(value_str) > str_max_chars:
                return value_type, value_str
            value_str += ', '
        value_str  = value_str[:-2] + '}'
        return value_type, value_str

    if value_type in float_types and float_precision > 0:
        # Round float values.
        value = round(float(value), float_precision)

    if value_type in str_types:
        value_str += "'%s'" % value
    elif value_type in data_types:
        value_str += str(value)
    elif in_iterator:
        # A non-displayed type inside an iterator: display the element type
        value_str += value_type

    return value_type, value_str


# Write out all events when the program finishes running.
def write_events():
    n_exceptions = 0
    with open(output_file, 'w', encoding='utf-8') as fid:
        for event in events:
            try:
                fid.write(event)
            except Exception as e:
                n_exceptions += 1
    if n_exceptions > 0:
        print('%d events could not be written to the output file.' % n_exceptions)
atexit.register(write_events)
