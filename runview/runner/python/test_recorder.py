import unittest
import tempfile
import os
import sys
import shutil
sys.path.append(os.path.dirname(__file__))
import recorder as rec
import numpy as np
import pandas as pd

class RecorderTest(unittest.TestCase):

    def setUp(self):
        temp_dir = tempfile.mkdtemp()
        self.output_file = os.path.join(temp_dir, 'recorder.txt')
        rec.events = []
        rec.output_dir = temp_dir
        rec.output_file = self.output_file
        rec.event_type_codes = {'get': 0, 'set': 1, 'call': 2, 'post': 3}
        self.c = rec.event_type_codes
        rec.event_file_codes = {'source.py': 194, 'func.py': 66, 'my_file.py': 0, 'my.py': 3}
        rec.float_precision = 3
        rec.str_max_chars = 50
        rec.max_occurences = 100

    def tearDown(self):
        if os.path.isdir('recorder_output'):
            shutil.rmtree('recorder_output')
            shutil.rmtree('__pycache__')

    def test_record_get(self):
        x = 125
        rec.record_event('get',loc=('source.py', 4, 22, 4, 23), include_value=True, value=x)
        rec.record_event('get', loc=('source.py', 4, 29, 4, 30), include_value=True, value=x)
        x += 7
        rec.record_event('get', loc=('source.py', 14, 0, 14, 1), include_value=True, value=x)
        rec.write_events()
        self.verify_strings(filename=self.output_file, included=[
            "0,194,4,22,4,23,'int','125'\n",
            "0,194,4,29,4,30,'int','125'\n",
            "0,194,14,0,14,1,'int','132'\n"])

    def test_record_set(self):
        rec.record_event('set', loc=('my.py', 1, 0, 1, 4))
        rec.write_events()
        self.verify_strings(filename=self.output_file,
                            included=["1,3,1,0,1,4\n"])

    def test_record_func_call(self):
        tmp = rec.str_max_chars
        rec.str_max_chars = 11
        rec.record_event('call', call_id=12, loc=('func.py', 23, 0, 23, 16))
        rec.record_event('get', loc=('func.py', 23, 0, 23, 4), include_value=True, value=True)
        rec.record_event('post', call_id=12, include_value=True, value='returned value')
        rec.write_events()
        # Verify call and post events + truncated return value.
        self.verify_strings(filename=self.output_file, included=[
            '2,12,66,23,0,23,16\n',
            "0,66,23,0,23,4,'bool','True'\n",
            "3,12,'str','\\'returned v...'\n"])
        rec.str_max_chars = tmp

    def test_rounding(self):
        rec.record_event('call', call_id=12, loc=('func.py', 3, 10, 3, 26))
        rec.record_event('get', loc=('func.py', 5, 8, 5, 14), include_value=True, value=1.5574453)
        rec.record_event('post', call_id=12, include_value=True,
                         value={0.9956: 'abc', -21.55: 3.141593, (2.00001, 3): [b'by']})
        rec.write_events()
        # Verify call and post events + truncated return value.
        self.verify_strings(filename=self.output_file, included=[
            '2,12,66,3,10,3,26\n',
            "0,66,5,8,5,14,'float','1.557'\n",
            "3,12,'dict','{0.996: \\'abc\\', -21.55: 3.142, (2.0, 3): [b\\'by\\']}'\n"])

    def test_numpy(self):
        rec.record_event('get', loc=('func.py', 15, 1, 15, 4), include_value=True,
                         value = np.array([2.66667, -1.5, 0]))
        rec.record_event('get', loc=('func.py', 16, 11, 16, 19), include_value=True,
                         value={np.uint32(77), np.int64(-1000)})
        rec.record_event('get', loc=('func.py', 16, 11, 16, 25), include_value=True,
                         value=[np.inf, np.int16(-11), np.str_('numpy...')])
        s = pd.Series([1, 2, 3])
        rec.record_event('get', loc=('func.py', 1, 11, 1, 24), include_value=True,
                         value=s.values)
        df = pd.DataFrame({'col1': [-4, 5, -11], 'col2': [7, -77, -777]})
        rec.record_event('get', loc=('func.py', 1, 18, 1, 28), include_value=True,
                         value=df['col2'].values)

        rec.write_events()
        self.verify_strings(filename=self.output_file, included=[
            "0,66,15,1,15,4,'ndarray','[2.667, -1.5, 0.0]'\n",
            "0,66,16,11,16,19,'set','{", # set order is unpredictable
            "-1000",
            "0,66,16,11,16,25,'list','[inf, -11, \\'numpy...\\']'\n"])

    def test_special_characters(self):
        # Verify that special characters are handled in a way that makes them readable
        # in JavaScript when they need to be consumd and displayed.e
        rec.str_max_chars = 100
        rec.record_event('get', loc=('func.py', 23, 0, 23, 4), include_value=True,
                         value='line\nbreak')
        rec.record_event('call', call_id=55, loc=('func.py', 4, 16, 5, 42))
        rec.record_event('post', call_id=55, include_value=True,
                         value="'sla\\sh\\ quotes'")
        rec.record_event('get', loc=('func.py', 13, 14, 13, 41), include_value=True,
                         value='\tt\ta\tb\ts\t')
        rec.write_events()
        self.verify_strings(filename=self.output_file, included=[
            "0,66,23,0,23,4,'str','\\'line\\nbreak\\''\n",
            "3,55,'str','\\'\\'sla\\\\sh\\\\ quotes\\'\\''\n",
            "0,66,13,14,13,41,'str','\\'\\tt\\ta\\tb\\ts\\t\\''\n",
        ])

    def test_max_occurrences(self):
        # Recorder should stop recording events once the limit is reached.

        rec.max_occurrences = 3
        rec.record_event('get', loc=('func.py', 3, 0, 3, 14),
                         include_value=True, value = 'one')
        rec.record_event('get', loc=('func.py', 3, 0, 3, 14),
                         include_value=True, value = 'two')
        rec.record_event('get', loc=('func.py', 3, 0, 3, 14),
                         include_value=True, value = 'three')
        rec.record_event('get', loc=('func.py', 3, 0, 3, 14),
                         include_value=True, value = 'four')
        rec.record_event('get', loc=('func.py', 3, 0, 3, 14),
                         include_value=True, value = 'five')
        rec.write_events()
        self.verify_strings(filename=self.output_file, included=[
            "0,66,3,0,3,14,'str','\\'one\\''\n",
            "0,66,3,0,3,14,'str','\\'two\\''\n",
            "0,66,3,0,3,14,'str','\\'three\\''\n",
        ])
        with open(self.output_file) as fid:
            output = fid.read()
        self.assertNotIn('four', output)
        self.assertNotIn('five', output)

        # Verify with call events, where location should be inferred from call ID.
        rec.record_event('call', call_id=4, loc=('func.py', 13, 9, 14, 58))
        rec.record_event('post', call_id=4, include_value=True, value=100)
        rec.record_event('call', call_id=4, loc=('func.py', 13, 9, 14, 58)) # causes exception
        # Another call from the same scope but different location.
        # Should not add to the count for 13,9,14,58.
        rec.record_event('call', call_id=4, loc=('func.py', 10, 22, 10, 34))
        rec.record_event('post', call_id=4, include_value=True, value=-111)
        rec.record_event('call', call_id=4, loc=('func.py', 13, 9, 14, 58))
        rec.record_event('post', call_id=4, include_value=True, value=300)
        # This is the 4th call (2 returned, 1 errored), so shouldn't be recorded.
        rec.record_event('call', call_id=4, loc=('func.py', 13, 9, 14, 58))
        rec.record_event('post', call_id=4, include_value=True, value=400)
        rec.record_event('call', call_id=4, loc=('func.py', 13, 9, 14, 58))
        rec.record_event('post', call_id=4, include_value=True, value=500)
        rec.write_events()
        self.verify_strings(filename=self.output_file, included=[
            "2,4,66,13,9,14,58\n",
            "3,4,'int','100'\n",
            "2,4,66,13,9,14,58\n",
            "2,4,66,10,22,10,34\n",
            "3,4,'int','-111'\n",
            "2,4,66,13,9,14,58\n",
            "3,4,'int','300'\n",
        ])
        with open(self.output_file) as fid:
            output = fid.read()
        self.assertNotIn('400', output)
        self.assertNotIn('500', output)
        self.assertEqual(output.count('13,9,14,58'), 3)

    def test_data_types(self):
        # Test recording of values from non-standard data types.

        rec.record_event('get',loc=('source.py', 4, 22, 4, 23), include_value=True, value=ValueError('error!'))
        rec.write_events()

        # No value recorded for the list.
        self.verify_strings(filename=self.output_file, included=["0,194,4,22,4,23,'ValueError',''\n"])

        rec.data_types |= {'ValueError', 'ndarray'}
        rec.record_event('get',loc=('source.py', 4, 43, 4, 48), include_value=True, value=ValueError('error!'))
        rec.write_events()

        # Value recorded for the tuple.
        self.verify_strings(filename=self.output_file, included=["0,194,4,43,4,48,'ValueError','error!'\n"])
        rec.data_types.remove('ValueError')
        rec.data_types.remove('ndarray')

    def test_empty(self):
        rec.record_event('get', loc=('func.py', 23, 0, 23, 4), include_value=True, value=())
        rec.record_event('get', loc=('func.py', 25, 0, 25, 4), include_value=True, value=[])
        rec.record_event('get', loc=('func.py', 27, 0, 27, 4), include_value=True, value={})
        rec.record_event('get', loc=('func.py', 29, 0, 29, 4), include_value=True, value=set())
        rec.write_events()
        self.verify_strings(filename=self.output_file, included=[
            "0,66,23,0,23,4,'tuple','()'\n",
            "0,66,25,0,25,4,'list','[]'\n",
            "0,66,27,0,27,4,'dict','{}'\n",
            "0,66,29,0,29,4,'set','Empty set'\n",
        ])

    def test_scope(self):
        self.assertEqual(rec.scope_id, -1)
        self.assertEqual(rec.get_scope_id(), 0)
        self.assertEqual(rec.get_scope_id(), 1)
        self.assertEqual(rec.get_scope_id(), 2)

    def verify_strings(self, *, filename=None, text='', included=(), excluded=()):

        if filename is not None:
            with open(filename) as fid:
                text = fid.read()

        positions = []
        for i, included_str in enumerate(included):
            pos = text.find(included_str)
            self.assertNotEqual(pos, -1, msg='String not found in text:\n%s' % included_str)
            positions.append(pos)

            # Verify that the indent is correct.
            msg = 'Wrong indent for string: %s' % included_str
            if included_str[0] in (' ', '\t'):
                self.assertGreater(pos, 0, msg=msg)
                self.assertFalse(text[pos - 1] in (' ', '\t'), msg=msg)
            else: # No expected indent
                self.assertTrue(pos == 0 or (text[pos - 1] not in (' ', '\t')), msg=msg)

            # Replace substring with blank string.
            text = text[:pos] + '-' * len(included_str) + text[pos + len(included_str):]

            # Verify that the strings appear in the same order as in the input list.
            if i > 0:
                self.assertTrue(positions[i] > positions[i - 1],
                                msg='Strings "%s" and "%s" appear in the wrong order' % (included_str, included[i - 1]))

        self.assertTrue(all(positions[i] <= positions[i + 1] for i in range(len(positions) - 1)))

        for excluded_str in excluded:
            self.assertNotIn(excluded_str, text, msg='String %s found in file %s' % (excluded_str, filename))

if __name__ == '__main__':
    unittest.main()
