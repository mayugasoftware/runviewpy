import tkinter as tk
import src.GUI.gui as gui

var1 = 'piece container 1'

class PieceContainer():
    var2 = 'piece container 2'

    def __init__(self, *, parent, n_slots):
        self.n_slots = n_slots
        self.slots = [None] * n_slots
        self.parent = parent
        self.var3 = 'piece container 3'
        var4 = 'piece container 4'
        if var4 == 'not that':
            self.var5 = 1
        else:
            self.var5 = 2

    def reset(self):
        self.slots = [None] * self.n_slots

    def is_slot_occupied(self, slot_index):
        return self.slots[slot_index] is not None

    def is_slot_free(self, slot_index):
        return self.slots[slot_index] is None

    def insert_piece(self, *, slot_index, piece):
        if self.is_slot_occupied(slot_index):
            raise(IndexError('Cannot insert piece into slot %d, it is already populated' % slot_index))
        self.slots[slot_index] = piece

    def remove_piece(self, slot_index):
        if self.is_slot_free(slot_index):
            raise(IndexError('No piece to remove in slot %d' % slot_index))
        piece = self.slots[slot_index]
        self.slots[slot_index] = None
        return piece

    def add_piece_gui(self, *, master, location, position, piece):
        # Add a button element representing an occupied slot to a tkinter window.
        button = tk.Button(master=master, background=gui.PIECE_COLOR, text=str(piece.index+1), font = ('Sans','10','bold'))
        args = (self, position, button)
        button.configure(command=lambda: self.parent.piece_button_clicked(args))
        piece_size = gui.BUTTON_SIZE_PT
        button.width = piece_size
        button.height = piece_size
        button.place(x=location[0], y=location[1])

    def add_empty_slot_gui(self, *, master, location, position):
        # Add a button element representing an empty slot to a tkinter window.
        args = (self, position,)
        button = tk.Button(master=master, background=gui.EMPTY_SLOT_COLOR)
        args = (self, position, button)
        button.configure(command=lambda: self.parent.piece_button_clicked(args))
        piece_size = gui.BUTTON_SIZE_PT
        button.width = piece_size
        button.height = piece_size
        button.place(x=location[0], y=location[1])