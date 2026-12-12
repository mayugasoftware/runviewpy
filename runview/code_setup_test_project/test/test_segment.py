import unittest
import numpy as np
from test.abstract_test import AbstractTest


class SegmentTest(AbstractTest):

    def test_constructor(self):
        self.assertTrue(self.segment.sound.shape, (661500, 2))

    def test_divide(self):
        # Divide audio into any number of pieces.

        pieces = self.segment.divide(7, random_seed=43)
        self.assertEqual(len(pieces), 7)
        self.assertEqual([piece.index for piece in pieces], [3, 5, 2, 6, 1, 0, 4])
        # Segment parts should make up the whole segment when put together.
        np.testing.assert_equal(np.vstack([piece.sound for piece in pieces]), self.segment.sound)


if __name__ == '__main__':
    unittest.main(exit=False)