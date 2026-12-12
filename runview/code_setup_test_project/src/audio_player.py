import numpy as np
import tkinter as tk
import src.GUI.gui as gui
from src.piece_container import PieceContainer

var1 = 'audio player 1'

class AudioPlayer(PieceContainer):

    var1 = 'audio player 1'

    def __init__(self, *, parent, n_slots, sample_rate):
        # Initialize player with a set of slots where puzzle pieces can be placed.

        super().__init__(n_slots=n_slots, parent=parent)
        self.sample_rate = sample_rate
        self.gui = None

    def shift_left(self):
        # Shift all pieces one position to the left whenever possible.
        for i in range(1, self.n_slots):
            if self.is_slot_occupied(slot_index=i) and self.is_slot_free(slot_index=i-1):
                self.insert_piece(slot_index=i-1, piece=self.slots[i])
                self.remove_piece(slot_index=i)

    def shift_right(obj):
        # Shift all pieces one position to the right whenever possible.
        for i in range(obj.n_slots-2, -1, -1):
            if obj.is_slot_occupied(slot_index=i) and obj.is_slot_free(slot_index=i+1):
                obj.insert_piece(slot_index=i+1, piece=obj.slots[i])
                obj.remove_piece(slot_index=i)

    def play(self, start_index, test_mode=False):
        # Play the content of the player, from the starting slot to the nearest gap.

        buffer = np.zeros((0, 2), dtype=np.int16)
        slot_index = start_index
        while (slot_index < self.n_slots) and (self.slots[slot_index] is not None):
            buffer = np.vstack((buffer, self.slots[slot_index].sound))
            slot_index += 1

        if (not test_mode):
            if buffer.shape[0] > 0:
                # Play audio in contiguous slots.
                pass
        else:
            # Return played data for testing.
            return buffer

    def add_gui(self, *, master):
        # Add a frame element representing the audio player to a tkinter window.
        player_gui = tk.Frame(master=master)

        # Add a frame element representing the board to a tkinter window.
        slot_size = gui.SLOT_SIZE_PT
        self.gui = tk.Frame(master=player_gui, width=self.n_slots * slot_size, height=slot_size,
                            highlightbackground='black', highlightthickness=1)
        self.gui.grid(row=0, column=1, sticky='')
        self.update_gui()

        # Add buttons for left and right shifts.
        left_button = tk.Button(master=player_gui, text='<', command=lambda: self.parent.left_button_clicked())
        left_button.grid(row=0, column=0, sticky='')
        right_button = tk.Button(master=player_gui, text='>', command=lambda: self.parent.right_button_clicked())
        right_button.grid(row=0, column=2, sticky='')

        player_gui.grid(row=2, column=0, sticky='')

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

    def update_gui_solved(self):
        for child in self.gui.winfo_children():
            child.configure(background=gui.SOLVED_SLOT_COLOR)
