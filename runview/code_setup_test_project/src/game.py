from segment import Segment
from board import Board
from audio_player import AudioPlayer
import tkinter as tk
import src.GUI.gui as gui


class Game():

    def __init__(self, *, segment: Segment, n_pieces, board_size, test_mode=False):
        # Initialize a game from an audio segment.

        if board_size < n_pieces:
            raise(ValueError('Board size must be at least the number of pieces'))

        self.n_pieces = n_pieces
        self.segment = segment
        self.solution = segment.divide(n_pieces=n_pieces)
        self.board = Board(parent=self, n_slots=board_size)
        self.audio_player = AudioPlayer(parent=self, n_slots=n_pieces, sample_rate=segment.sample_rate)
        self.test_mode = test_mode

        # Attributes related to GUI.
        self.gui = None
        # Game state, 0: waiting for button click, 1: button clicked, waiting for second click, 2: puzzle solved.
        self.state = 0
        # Information about the button currently activated.
        self.first_click_info = None

    def start(self, *, random_seed):
        # Start or restart a game with pieces scattered randomly on the board.

        self.board.load_pieces(pieces=self.solution, random_seed=random_seed)
        self.audio_player.reset()

        if not self.test_mode:
            # Start a new GUI window.
            self.start_gui()

    def move_piece(self, *, origin, origin_index, destination, destination_index):
        # Origin and destination are: 1 (board) or 2 (audio player)

        containers = (None, self.board, self.audio_player)
        if origin not in (1, 2):
            raise(ValueError('Origin must be 1 (board) or 2 (audio player)'))
        if destination not in (1, 2):
            raise(ValueError('Destination must be 1 (board) or 2 (audio player)'))
        origin = containers[origin]
        destination = containers[destination]

        if (origin.is_slot_occupied(origin_index)) and (destination.is_slot_free(destination_index)):
            piece = origin.remove_piece(slot_index=origin_index)
            destination.insert_piece(slot_index=destination_index, piece=piece)
            return True
        return False

    def move_piece_board_board(self, *, from_index, to_index):
        return self.move_piece(origin=1, origin_index=from_index, destination=1, destination_index=to_index)

    def move_piece_board_player(self, *, from_index, to_index):
        return self.move_piece(origin=1, origin_index=from_index, destination=2, destination_index=to_index)

    def move_piece_player_board(self, *, from_index, to_index):
        return self.move_piece(origin=2, origin_index=from_index, destination=1, destination_index=to_index)

    def move_piece_player_player(self, *, from_index, to_index):
        return self.move_piece(origin=2, origin_index=from_index, destination=2, destination_index=to_index)

    def check_solution(self):
        # Check if the pieces in the audio player form the full solution in the right order.

        for i in range(self.n_pieces):
            if self.audio_player.slots[i] != self.solution[i]:
                return False
        return True

    def start_gui(self):
        self.gui = tk.Tk()
        self.gui.title('Audio Puzzle')
        self.board.add_gui(master=self.gui)

        spacer = tk.Frame(master=self.gui, width=gui.BUTTON_SIZE_PT, height=gui.BUTTON_SIZE_PT)
        spacer.grid(row=1, column=0, sticky='')

        self.audio_player.add_gui(master=self.gui)

        spacer = tk.Frame(master=self.gui, width=gui.BUTTON_SIZE_PT, height=gui.BUTTON_SIZE_PT)
        spacer.grid(row=3, column=0, sticky='')

        play_solution_button = tk.Button(master=self.gui, text='Play Solution', command=self.segment.play)
        play_solution_button.grid(row=4, column=0, sticky='')

        self.gui.mainloop()

    def piece_button_clicked(self, args):
        # GUI interaction with one of the slots.

        if self.state == 0:
            # First button click.

            # origin, slot_index, button = args
            origin = args[0]
            slot_index = args[1]
            button = args[2]

            if origin.is_slot_free(slot_index):
                # If the user clicked is on a free slot, do nothing.
                return

            # Keep all the information about the first click until the user clicks on a second location.
            self.first_click_info = args

            # Mark the slot that was clicked.
            button.configure(background=gui.CLICKED_PIECE_COLOR)

            # Set the state to "waiting for second click".
            self.state = 1

        elif self.state == 1:
            # Second button click.

            # destination, slot_index, button = args
            destination = args[0]
            slot_index = args[1]
            button = args[2]

            # Set the previously clicked button back to the original color.
            first_click_button = self.first_click_info[2]
            first_click_button.configure(background=gui.PIECE_COLOR)

            if button == first_click_button:
                # Two clicks on the same button means "play".
                # On the board it is just the piece, in audio player it's a contiguous segment starting at the piece.
                if destination == self.board:
                    destination.slots[slot_index].play()
                elif destination == self.audio_player:
                    self.audio_player.play(start_index=slot_index)

            elif destination.is_slot_occupied(slot_index=slot_index):
                # If second click is on occupied slot, do nothing.
                pass

            else:
                # Move a piece.
                origin = self.first_click_info[0]
                origin_index = self.first_click_info[1]
                destination.insert_piece(piece=origin.slots[origin_index], slot_index=slot_index)
                origin.remove_piece(slot_index=self.first_click_info[1])

                # Update GUIs for board and/or audio player.
                origin.update_gui()
                if destination != origin:
                    destination.update_gui()

                if self.check_solution():
                    # Puzzle solved, end the game.
                    self.audio_player.update_gui_solved()
                    self.gui.update()
                    self.audio_player.play(start_index=0)
                    self.state = 2
                    return

            # Set the state to "waiting for first click".
            self.state = 0

    def left_button_clicked(self):
        if self.state != 2:
            self.audio_player.shift_left()
            self.audio_player.update_gui()

    def right_button_clicked(self):
        if self.state != 2:
            self.audio_player.shift_right()
            self.audio_player.update_gui()


if __name__ == '__main__':
    segment = Segment(wav_file='../wav/bart.wav')
    game = Game(segment=segment, n_pieces=5, board_size=16)

    # segment = Segment(wav_file='d:\\music_puzzle\\wav\\guitar.wav')
    # game = Game(segment=segment, n_pieces=5, board_size=16)

    # segment = Segment(wav_file='d:\\music_puzzle\\wav\\piano.wav')
    # game = Game(segment=segment, n_pieces=8, board_size=20)

    game.start(random_seed=55)