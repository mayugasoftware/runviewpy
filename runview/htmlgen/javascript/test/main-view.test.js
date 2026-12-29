describe('Main View Test', () =>  {

    beforeEach(async () => {

        const projectTree = ['my/root/directory', ['src', ['GUI', 'gui.py'], 'audio_player.py', 'audio_to_arrays.py', 'board.py', 'game.py', 'piece.py', 'piece_container.py', 'segment.py'], ['test', '__init__.py', 'abstract_test.py', 'test_audio_player.py', 'test_board.py', 'test_game.py', 'test_segment.py']]

        const pythonCode = {
            'src/piece.py':
            `class Piece():

                def __init__(self, *, sound, sample_rate, index):
                    # Initialize puzzle piece with sound data.

                    self.sound = sound
                    self.sample_rate = sample_rate
                    self.index = index
                    self.gui = None

                def play(self, *, test_mode=False):
                    if not test_mode:
                        pass
                    else:
                        return self.sound

            `,

            'src/segment.py':
`from scipy.io import wavfile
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

    def play(self, test_mode=False):
        if not test_mode:
            pass
        else:
            return self.sound

`,

           'test/abstract_test.py':
`import unittest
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

    def verify_error(self, func, error_type=BaseException, strings_in_message=None):
        # Verify that a function throws an error of a specific type.
        # Optionally verify that the error message contains one or more strings.
        with self.assertRaises(error_type) as exp:
            func()
        if strings_in_message is not None:
            if type(strings_in_message) is str:
                strings_in_message = [strings_in_message]
            for s in strings_in_message:
                self.assertIn(s, str(exp.exception))`,

'test/test_segment.py':
`import unittest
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
    unittest.main(exit=False)`,

'test/__init__.py':
``,
        }

        const eventFileCodes = ['src/piece.py', 'src/segment.py', 'test/abstract_test.py', 'test/test_segment.py']
        
        const eventTypeCodes = ['import', 'func_def', 'get', 'set', 'call', 'post']

        const recordedEvents = [
            [0, 3, 0, 0, 0, 15],
            [0, 2, 0, 0, 0, 15],
            [0, 2, 1, 0, 1, 9],
            [0, 2, 2, 0, 2, 10],
            [0, 1, 0, 0, 0, 28],
            [0, 1, 1, 0, 1, 18],
            [4, 144, 2, 9, 40, 9, 48], // Call 1
            [4, 166, 2, 9, 40, 9, 48], // Call 2
            [0, 1, 2, 0, 2, 27],
            [1, 0, 2, 8, 2, 16],
            [1, 0, 10, 8, 10, 12],
            [1, 1, 21, 8, 21, 14],
            [1, 1, 31, 8, 31, 12],
            [2, 2, 9, 16, 9, 23, 'module'],
            [3, 2, 9, 4, 9, 13, 'str', 'C:\Temp\\tmpxxqvodvz\\audio_puzzle\\test\\test_data'],
            [2, 2, 12, 4, 12, 7, 'module'],
            [2, 2, 12, 4, 12, 12, 'list'],
            [2, 2, 12, 20, 12, 22, 'module'],
            [2, 1, 11, 11, 11, 25, 'bool', 'True'],
            [2, 1, 13, 37, 13, 44, 'int', '18'], // A
            [5, 166, 'string', 'returned!'],
            [2, 1, 13, 37, 13, 44, 'int', '19'], // B
            [2, 1, 13, 27, 13, 29, 'module'],
            [2, 1, 13, 37, 13, 41, 'tuple'],
            [5, 144, 'string', 'returned!'],
            [2, 1, 13, 37, 13, 44, 'str', 'n/a'] // C
        ]        

        this.mainView = new MainView()
        this.mainView.load({ projectTree: projectTree, pythonCode: pythonCode, recordedEvents: recordedEvents,
             eventFileCodes: eventFileCodes, eventTypeCodes: eventTypeCodes})
    })

    it ('Initial state', () => {

        // Title and browser view.
        expect(this.mainView.viewPanel.children.length).toBe(2)

        // Title should include the project root directory.
        expect(this.mainView.titleDiv.textContent).toContain('my/root/directory')

        // Only the selector browser should be shown, no resizer or secondary browser.
        expect(this.mainView.viewPanelInner.children.length).toBe(1)
        expect(this.mainView.resizer).toBe(null)
        expect(this.mainView.secondaryBrowser).toBe(null)
        
        // No title for the event selection browser.
        expect(this.mainView.primaryBrowser.title).toBe(null)
    })

    it ('Downstream events', () => {
        // Test opening and closing the secondary browser from the event menu.
        // See comments in recordedEvents above to understand which events are being used.

        // Select a call event (Call 1) in test/abstract_test.py, then select downstream events from menu.
        this.mainView.primaryBrowser.fileSelector.click(1)
        this.mainView.primaryBrowser.fileSelector.click(2)
        this.mainView.primaryBrowser.fileView.selectChar(185)
        this.mainView.primaryBrowser.fileView.eventsDisplay.click(0)
        let eventIndex = this.mainView.primaryBrowser.fileView.eventsDisplay.selectedEventNum
        this.mainView.primaryBrowser.fileView.eventsDisplay.menuClick('downstream', eventIndex)

        // Newly opened secondary browser.
        let secondaryBrowser = this.mainView.secondaryBrowser

        // All events between the call and the return.
        expect(secondaryBrowser.eventsToHighlight.size).toBe(16)

        // A new secondary browser should have opened.
        expect(this.mainView.viewPanelInner.children.length).toBe(3) // browser + resizer + browser
        let secondaryPanel = this.mainView.viewPanelInner.children[2]
        let browsertitle = secondaryPanel.children[0]
        expect(browsertitle.textContent).toContain('downstream')
        expect(browsertitle.textContent).toContain(' 7')
       
        // Secondary browser should not enable clicks on events.
        expect(this.mainView.primaryBrowser.enableEventSelection).toBe(true)
        expect(secondaryBrowser.enableEventSelection).toBe(false)

        // Click on a downstream event location in the new event browser and verify that
        // the downstream occurrences are highlighted in the event table.
        secondaryBrowser.fileSelector.click(0) // src/segment.py
        secondaryBrowser.fileSelector.click(8)
        secondaryBrowser.fileView.selectChar(333)
        // Events A, B and C should be shown. Only A and B are downstream.
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows.length).toBe(3)
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows[0].classList).toContain('text-highlight') // A
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows[1].classList).toContain('text-highlight') // B
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows[2].classList).not.toContain('text-highlight') // C

        // Select a different event (Call 2) in the selection browser and show its downstream events.
        // This time only event A is downstream.
        this.mainView.primaryBrowser.fileView.eventsDisplay.click(1)
        eventIndex = this.mainView.primaryBrowser.fileView.eventsDisplay.selectedEventIndex
        this.mainView.primaryBrowser.fileView.eventsDisplay.menuClick('downstream', eventIndex)
        secondaryBrowser = this.mainView.secondaryBrowser
        secondaryPanel = this.mainView.viewPanelInner.children[2]
        browsertitle = secondaryPanel.children[0]
        expect(browsertitle.textContent).toContain('downstream')
        expect(browsertitle.textContent).toContain(' 8')
        secondaryBrowser.fileSelector.click(0)
        secondaryBrowser.fileSelector.click(8)
        secondaryBrowser.fileView.selectChar(333)
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows.length).toBe(3)
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows[0].classList).toContain('text-highlight') // A
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows[1].classList).not.toContain('text-highlight') // B
        expect(secondaryBrowser.fileView.eventsDisplay.eventRows[2].classList).not.toContain('text-highlight') // C

        // Click on "move to primary view" button.
        const primaryButton = secondaryBrowser.titleDiv.children[1]
        primaryButton.click()
        expect(this.mainView.resizer).toBe(null)
        expect(this.mainView.secondaryBrowser == null).toBeTrue()

        // The primary browser should show the last view of the closed secondary browser.
        const primaryBrowser = this.mainView.primaryBrowser
        
        expect(primaryBrowser.selectedFile).toBe('src/segment.py')
        expect(primaryBrowser.displayedFile).toBe('src/segment.py')
        expect(primaryBrowser.fileSelector.currDir).toEqual(['src'])
        const fileSelectorEntries = primaryBrowser.fileSelector.tableEntries
        expect(fileSelectorEntries[7].classList).not.toContain('text-selected')
        expect(fileSelectorEntries[8].classList).not.toContain('text-selected')
        expect(fileSelectorEntries[9].classList).toContain('text-selected')

        const fileView = primaryBrowser.fileView
        expect(fileView.selectedCharIndex).toBe(333)
        const chars = fileView.codeDisplay.charSpans
        expect(chars[327].classList).not.toContain('text-selected')
        expect(chars[328].classList).toContain('text-selected')
        expect(chars[334].classList).toContain('text-selected')
        expect(chars[335].classList).not.toContain('text-selected')

        const eventsDisplay = primaryBrowser.fileView.eventsDisplay
        // Event selection was disabled in secondary browser but should be allowed here.
        expect(eventsDisplay.enableEventSelection).toBe(true)
        // Whatever was highlighted in the secondary browser should not be highlighted now.
        expect(primaryBrowser.eventsToHighlight.size).toBe(0)
        expect(eventsDisplay.displayedEvents.length).toBe(3)
        // Nothing should be selected in the events table because selection was disabled in the secondary browser.
        expect(eventsDisplay.selectedEventNum).toBe(-1)
        // Events menu items should be disabled.
        expect(eventsDisplay.prevButton.classList).toContain('button-img-disabled')
        expect(eventsDisplay.nextButton.classList).toContain('button-img-disabled')

    }) // Downstream events

    it ('Range view', () => {
        // Test showing events based on index range.

        const minIndexBox = this.mainView.primaryBrowser.rangeMenu.children[1]
        const maxIndexBox = this.mainView.primaryBrowser.rangeMenu.children[3]
        const goButton = this.mainView.primaryBrowser.rangeMenu.children[4]

        minIndexBox.value = '14'
        this.mainView.primaryBrowser.rangeValueUpdate()

        // Invalid empty max, should not launch anything.
        goButton.click()
        expect(this.mainView.resizer).toBe(null)
        expect(this.mainView.secondaryBrowser).toBe(null)

        // Invalid max < min
        maxIndexBox.value = '13'
        this.mainView.primaryBrowser.rangeValueUpdate()
        goButton.click()
        expect(this.mainView.resizer).toBe(null)
        expect(this.mainView.secondaryBrowser).toBe(null)

        // Events 14 to 35 (exclusive).
        maxIndexBox.value = '22'
        this.mainView.primaryBrowser.rangeValueUpdate()
        goButton.click()
        expect(this.mainView.resizer).not.toBe(null)
        const secondaryView = this.mainView.secondaryBrowser
        expect(secondaryView.titleDiv.children[2].textContent).toContain('index: 14 to index: 22')
        expect(secondaryView.eventsToHighlight.size).toBe(9)
        for (let i = 14; i < 22; i++) {
            expect(secondaryView.eventsToHighlight.has(i)).toBe(true)
        }

        // Click on the "close" button.
        const closeButton = secondaryView.titleDiv.children[0]
        closeButton.click()
        expect(this.mainView.resizer).toBe(null)
        expect(this.mainView.secondaryBrowser).toBe(null)

    }) // Range view

}) // Main view test