import unittest
import os
import sys
import shutil
import tempfile
from src.segment import Segment


class AbstractTest(unittest.TestCase):
    TEST_DATA = os.path.join(os.path.dirname(__file__), 'test_data')

    # This enables running tests from any directory.
    sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'src'))
    SRC_DIR = os.path.join(os.path.dirname(__file__), '..', 'src')

    def setUp(self):

        # Create and delete a temporary directory for each test case.
        self.temp_dir = tempfile.mkdtemp()

        shutil.copy2(os.path.join(self.TEST_DATA, 'example.wav'), self.temp_dir)
        self.segment = Segment(os.path.join(self.temp_dir, 'example.wav'))

    def tearDown(self):
        # Delete the temporary directory.
        shutil.rmtree(self.temp_dir)

    def verify_error(self, func, error_type=BaseException, strings_in_message=None):
        # Verify that a function throws an error of a specific type.
        # Optionally verify that the error message contains one or more strings.
        with self.assertRaises(error_type) as exp:
            func()
        if strings_in_message is not None:
            if type(strings_in_message) is str:
                strings_in_message = [strings_in_message]
            for s in strings_in_message:
                self.assertIn(s, str(exp.exception))