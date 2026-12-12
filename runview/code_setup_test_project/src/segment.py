from scipy.io import wavfile
import numpy as np
from src.piece import Piece


class Segment():

    def __init__(self, wav_file):
        self.sample_rate, self.sound = wavfile.read(wav_file)

        dims = self.sound.shape
        if len(dims) == 1:
            # Convert to two channels.
            two_channels = np.zeros((dims[0], 2), dtype=self.sound.dtype)
            two_channels[:, 0] = self.sound
            two_channels[:, 1] = self.sound
            self.sound = two_channels

        elif dims[1] > 2:
            raise(TypeError('Only 1- or 2-channel audio files are supported'))

    def divide(self, n_pieces, random_seed=None):
        # Divide segment into a number of pieces of equal length.

        if random_seed is not None:
            np.random.seed(random_seed)

        parts = np.array_split(self.sound, n_pieces, axis=0)
        indices = np.random.permutation(n_pieces)
        return [Piece(sound=part, sample_rate=self.sample_rate, index=indices[i]) for i, part in enumerate(parts)]

    def play(self, test_mode=False):
        if not test_mode:
            pass
        else:
            return self.sound



