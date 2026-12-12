import numpy as np
import tkinter as tk
from src.piece_container import PieceContainer
import src.GUI.gui as gui

class Board(PieceContainer):

    def __init__(self, *, parent=None, n_slots):
        # A board is just a stub until a segment is loaded.
        super().__init__(n_slots=n_slots, parent=parent)
        self.gui = None

    def load_pieces(self, *, pieces, random_seed):
        # Load a set of pieces into the board.

        if random_seed is not None:
            np.random.seed(random_seed)

        self.reset()
        n_pieces = len(pieces)
        if self.n_slots < n_pieces:
            raise(ValueError('Not enough slots on board to place all pieces'))

        # Randomly populate the slots with pieces.
        piece_locations = np.random.permutation(self.n_slots)[:n_pieces]
        for i, loc in enumerate(piece_locations):
            self.slots[loc] = pieces[i]

    def play(self, *, slot_index, test_mode=False):
        if self.slots[slot_index] is None:
            raise(ValueError('No piece to play in slot %d' % slot_index))
        return self.slots[slot_index].play(test_mode=test_mode)

    def add_gui(self, *, master):
        # Add a frame element representing the board to a tkinter window.
        slot_size = gui.SLOT_SIZE_PT
        self.gui = tk.Frame(master=master, width=self.n_slots * slot_size, height=slot_size,
                            highlightbackground='black', highlightthickness=1)

        self.update_gui()

    def update_gui(self):

        # Delete all existing elements.
        for child in self.gui.winfo_children():
            child.destroy()

        # Place pieces in slots.
        slot_size = gui.SLOT_SIZE_PT
        offset = (gui.SLOT_SIZE_PT - gui.BUTTON_SIZE_PT) // 2
        for pos, slot in enumerate(self.slots):
            if slot is not None:
                self.add_piece_gui(master=self.gui, location=(pos * slot_size + offset, offset), position=pos, piece=slot)
            else:
                self.add_empty_slot_gui(master=self.gui, location=(pos * slot_size + offset, offset), position=pos)

        self.gui.grid(row=0, column=0, sticky='')
