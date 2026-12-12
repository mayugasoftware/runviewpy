import unittest
import numpy as np
from test.abstract_test import AbstractTest
from src.audio_player import AudioPlayer


class AudioPlayerTest(AbstractTest):

    def setUp(self):
        super().setUp()
        self.audio_player = AudioPlayer(n_slots=9, sample_rate=self.segment.sample_rate, parent=None)

    def test_constructor(self):
        self.assertTrue(self.audio_player.slots, [None] * 9)

    def test_move_pieces(self):
        pieces = self.segment.divide(9)

        # Add some pieces, 3 contiguous and 1 separate.
        self.audio_player.insert_piece(piece=pieces[5], slot_index=1)
        self.audio_player.insert_piece(piece=pieces[0], slot_index=2)
        self.audio_player.insert_piece(piece=pieces[8], slot_index=3)
        self.audio_player.insert_piece(piece=pieces[4], slot_index=7)

        self.assertEqual(self.audio_player.slots,
                         [None, pieces[5], pieces[0], pieces[8], None, None, None, pieces[4], None])

        # Move piece 8 from slot 3 to slot 5.
        self.assertFalse(self.audio_player.is_slot_free(3))
        self.assertTrue(self.audio_player.is_slot_free(5))
        piece_8 = self.audio_player.remove_piece(slot_index=3)
        self.assertEqual(self.audio_player.slots,
                         [None, pieces[5], pieces[0], None, None, None, None, pieces[4], None])
        self.audio_player.insert_piece(slot_index=5, piece=piece_8)
        self.assertEqual(self.audio_player.slots,
                         [None, pieces[5], pieces[0], None, None, pieces[8], None, pieces[4], None])

        # Trying to get a piece from an empty slot.
        def func(): self.audio_player.remove_piece(slot_index=8)
        self.verify_error(func, strings_in_message='No piece to remove in slot 8')

        # Trying to add a piece to a full slot:
        def func(): self.audio_player.insert_piece(slot_index=2, piece=piece_8)
        self.verify_error(func, strings_in_message='Cannot insert piece into slot 2, it is already populated')

    def test_shift_left(self):
        pieces = self.segment.divide(5)
        self.audio_player.insert_piece(piece=pieces[0], slot_index=1)
        self.audio_player.insert_piece(piece=pieces[1], slot_index=3)
        self.audio_player.insert_piece(piece=pieces[2], slot_index=4)
        self.audio_player.insert_piece(piece=pieces[3], slot_index=7)
        self.audio_player.insert_piece(piece=pieces[4], slot_index=8)

        # Shift left: all pieces have a place to move to.
        self.audio_player.shift_left()
        self.assertEqual(self.audio_player.slots,
                         [pieces[0], None, pieces[1], pieces[2], None, None, pieces[3], pieces[4], None])

        # Shift left again: piece 0 stays in place because it cannot move further.
        self.audio_player.shift_left()
        self.assertEqual(self.audio_player.slots,
                         [pieces[0], pieces[1], pieces[2], None, None, pieces[3], pieces[4], None, None])

    def test_shift_right(self):
        pieces = self.segment.divide(5)
        self.audio_player.insert_piece(piece=pieces[0], slot_index=1)
        self.audio_player.insert_piece(piece=pieces[1], slot_index=3)
        self.audio_player.insert_piece(piece=pieces[2], slot_index=4)
        self.audio_player.insert_piece(piece=pieces[3], slot_index=6)
        self.audio_player.insert_piece(piece=pieces[4], slot_index=7)

        # Shift right: all pieces have a place to move to.
        self.audio_player.shift_right()
        self.assertEqual(self.audio_player.slots,
                         [None, None, pieces[0], None, pieces[1], pieces[2], None, pieces[3], pieces[4]])

        # Shift right again: pieces 3 and 4 stay in place because it cannot move further.
        self.audio_player.shift_right()
        self.assertEqual(self.audio_player.slots,
                         [None, None, None, pieces[0], None, pieces[1], pieces[2], pieces[3], pieces[4]])

    def test_play(self):

        pieces = self.segment.divide(9)

        # Add some pieces, 3 contiguous and 1 separate.
        self.audio_player.insert_piece(piece=pieces[5], slot_index=1)
        self.audio_player.insert_piece(piece=pieces[0], slot_index=2)
        self.audio_player.insert_piece(piece=pieces[8], slot_index=3)
        self.audio_player.insert_piece(piece=pieces[4], slot_index=7)

        # Play sequence of 3 pieces.
        play_data = self.audio_player.play(start_index=1, test_mode=True)
        np.testing.assert_equal(play_data, np.vstack((pieces[5].sound, pieces[0].sound, pieces[8].sound)))

        # Play sequence of 2 out of 3 consecutive pieces.
        play_data = self.audio_player.play(start_index=2, test_mode=True)
        np.testing.assert_equal(play_data, np.vstack((pieces[0].sound, pieces[8].sound)))

        # Play sequence of a single piece.
        play_data = self.audio_player.play(start_index=7, test_mode=True)
        np.testing.assert_equal(play_data, pieces[4].sound)

        # Try to play empty slots.
        play_data = self.audio_player.play(start_index=0, test_mode=True)
        np.testing.assert_equal(play_data, np.zeros((0, 2), dtype=int))
        play_data = self.audio_player.play(start_index=8, test_mode=True)
        np.testing.assert_equal(play_data, np.zeros((0, 2), dtype=int))

        # Move a piece from slot 3 to slot 8.
        self.audio_player.remove_piece(3)
        self.audio_player.insert_piece(piece=pieces[8], slot_index=8)

        # Playing from slot 1 should now result in two pieces.
        play_data = self.audio_player.play(start_index=1, test_mode=True)
        np.testing.assert_equal(play_data, np.vstack((pieces[5].sound, pieces[0].sound)))

        # Piece is now in new slot.
        play_data = self.audio_player.play(start_index=8, test_mode=True)
        np.testing.assert_equal(play_data, pieces[8].sound)


if __name__ == '__main__':
    unittest.main(exit=False)