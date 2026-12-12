import unittest
import numpy as np
from test.abstract_test import AbstractTest
from src.board import Board


class BoardTest(AbstractTest):

    def test_load_pieces(self):
        board = Board(n_slots=12)
        pieces = self.segment.divide(4)
        board.load_pieces(pieces=pieces, random_seed=45)
        self.assertEqual(board.slots,
                         [None, None, pieces[0], None, None, None, pieces[1], pieces[3], pieces[2], None, None, None])

        board = Board(n_slots=3)
        def func(): board.load_pieces(pieces=pieces, random_seed=45)
        self.verify_error(func, strings_in_message='Not enough slots on board to place all pieces')

    def test_play(self):
        board = Board(n_slots=12)
        pieces = self.segment.divide(4)
        board.load_pieces(pieces=pieces, random_seed=45)
        sound = board.play(slot_index=6, test_mode=True)

        # The play function in the board object should call the play function in the corresponding piece object.
        exp_sound = pieces[1].play(test_mode=True)
        np.testing.assert_equal(sound, exp_sound)

        # Trying to play an empty slot.
        def func(): board.play(slot_index=4, test_mode=True)
        self.verify_error(func, strings_in_message='No piece to play in slot 4')

    def test_move_pieces(self):
        board = Board(n_slots=12)
        pieces = self.segment.divide(4)
        board.load_pieces(pieces=pieces, random_seed=45)

        # Move piece 3 from slot 7 to slot 0.
        self.assertFalse(board.is_slot_free(7))
        self.assertTrue(board.is_slot_free(0))
        piece_3 = board.remove_piece(slot_index=7)
        self.assertEqual(board.slots,
                         [None, None, pieces[0], None, None, None, pieces[1], None, pieces[2], None, None, None])
        board.insert_piece(slot_index=0, piece=piece_3)
        self.assertEqual(board.slots,
                         [pieces[3], None, pieces[0], None, None, None, pieces[1], None, pieces[2], None, None, None])

        # Trying to get a piece from an empty slot.
        def func(): board.remove_piece(slot_index=11)
        self.verify_error(func, strings_in_message='No piece to remove in slot 11')

        # Trying to add a piece to a full slot:
        def func(): board.insert_piece(slot_index=6, piece=piece_3)
        self.verify_error(func, strings_in_message='Cannot insert piece into slot 6, it is already populated')


if __name__ == '__main__':
    unittest.main(exit=False)