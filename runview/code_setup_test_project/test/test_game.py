import unittest
import numpy as np
from test.abstract_test import AbstractTest
from src.game import Game


class GameTest(AbstractTest):

    def setUp(self):
        super().setUp()
        self.game = Game(segment=self.segment, n_pieces=11, board_size=16, test_mode=True)

    def test_constructor(self):
        self.assertEqual(len(self.game.solution), 11)
        pieces = self.segment.divide(11)
        [np.testing.assert_equal(self.game.solution[i].sound, pieces[i].sound) for i in range(11)]
        self.assertEqual(self.game.board.slots, [None] * 16)
        self.assertEqual(self.game.audio_player.slots, [None] * 11)

    def test_start(self):
        # Start a game. Board should be populated with all pieces, audio player should be empty.

        self.game.start(random_seed=55)
        pieces = self.game.solution
        exp_slots = [pieces[6], pieces[8], pieces[1], pieces[5], pieces[4], None, pieces[7], None,
                     None, pieces[0], None, pieces[9], pieces[2], None, pieces[3], pieces[10]]
        self.assertEqual(self.game.board.slots, exp_slots)
        self.assertEqual(self.game.audio_player.slots, [None] * 11)

        # Move a piece and restart.
        self.game.move_piece(origin=1, origin_index=4, destination=2, destination_index=2)
        self.assertTrue(self.game.board.is_slot_free(4))
        self.assertTrue(self.game.audio_player.is_slot_occupied(2))
        self.game.start(random_seed=55)
        self.assertEqual(self.game.board.slots, exp_slots)
        self.assertEqual(self.game.audio_player.slots, [None] * 11)

    def test_move_pieces(self):
        # Move pieces within and between the board and the audio player.
        # exp_slots = [pieces[6], pieces[8], pieces[1], pieces[5], pieces[4], None, pieces[7], None,
        #              None, pieces[0], None, pieces[9], pieces[2], None, pieces[3], pieces[10]]

        self.game.start(random_seed=55)

        # From occupied slot to free slot.
        moved = self.game.move_piece_board_board(from_index=1, to_index=13)
        self.assertTrue(moved)
        self.assertTrue(self.game.board.is_slot_free(1))
        self.assertEqual(self.game.board.slots[13], self.game.solution[8])

        # From board to player.
        moved = self.game.move_piece_board_player(from_index=4, to_index=8)
        self.assertTrue(moved)
        self.assertTrue(self.game.board.is_slot_free(4))
        self.assertEqual(self.game.audio_player.slots[8], self.game.solution[4])

        # Into occupied slot: should not work.
        moved = self.game.move_piece_player_board(from_index=8, to_index=0)
        self.assertFalse(moved)
        self.assertEqual(self.game.board.slots[0], self.game.solution[6])
        self.assertEqual(self.game.audio_player.slots[8], self.game.solution[4])

        # From empty slot: should do nothing.
        moved = self.game.move_piece_board_player(from_index=1, to_index=0)
        self.assertFalse(moved)
        self.assertEqual(self.game.board.slots[0], self.game.solution[6])
        self.assertTrue(self.game.audio_player.is_slot_free(0))

        # Move within audio player.
        moved = self.game.move_piece_player_player(from_index=8, to_index=5)
        self.assertTrue(moved)
        self.assertTrue(self.game.audio_player.is_slot_free(8))
        self.assertEqual(self.game.audio_player.slots[5], self.game.solution[4])

    def test_check_solution(self):
        # Check if pieces are laid out the right way in the audio player.

        self.game.start(random_seed=1)

        # Empty player.
        self.assertFalse(self.game.check_solution())

        # Full solution.
        self.game.audio_player.slots = self.game.solution.copy()
        self.assertTrue(self.game.check_solution())

        # Some slots not populated.
        self.game.audio_player.slots[4] = None
        self.assertFalse(self.game.check_solution())

        # All slots populated, but not in the right order.
        self.game.audio_player.slots[4] = self.game.solution[5]
        self.game.audio_player.slots[5] = self.game.solution[4]
        self.assertFalse(self.game.check_solution())


if __name__ == '__main__':
    unittest.main(exit=False)