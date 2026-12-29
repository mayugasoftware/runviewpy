describe('Browser View Test', () =>  {

    beforeEach(() => {
        // Create a browser view from a JS file with code and events.

        const projectTree = ['my/root/directory', ['src', 'game.py', 'piece.py', 'segment.py'], ['test', 'abstract_test.py', 'test_segment.py']]

        const pythonCode = {
            'src/game.py':
            `class Game():

                def __init__(self, *, game):
                    # Just some dummy code.

                    self.sound = game
            `,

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

        const pythonEvents = {
            'src/piece.py': [
                new Event({ index: 13, eventType: 'class_def', file: 'src/piece.py', startPos: 6, endPos: 11, type: null, value: null, loc: [7, 9, 8, 24] }),
                new Event({ index: 17, eventType: 'func_def', file: 'src/piece.py', startPos: 155, endPos: 174, type: null, value: null, loc: [13, 19, 3, 59] }),
            ],
            'src/segment.py': [
                new Event({ index: 10, eventType: 'import', file: 'src/segment.py', startPos: 0, endPos: 28, loc: [7, 9, 8, 24], type: null, value: null }),
                new Event({ index: 11, eventType: 'import', file: 'src/segment.py', startPos: 40, endPos: 48, loc: [7, 9, 8, 24], type: null, value: null }),
                new Event({ index: 12, eventType: 'import', file: 'src/segment.py', startPos: 49, endPos: 60, loc: [16, 9, 18, 24], type: null, value: null }),
                new Event({ index: 34, eventType: 'get', file: 'src/segment.py', startPos: 211, endPos: 224, loc: [3, 9, 3, 24], type: 'bool', value: 'True'}),
                new Event({ index: 35, eventType: 'get', file: 'src/segment.py', startPos: 233, endPos: 247, loc: [4, 9, 5, 24], type: 'int', value: '18' }),
                new Event({ index: 36, eventType: 'get', file: 'src/segment.py', startPos: 233, endPos: 247, loc: [6, 9, 6, 31], type: 'int', value: '19' }),
                new Event({ index: 37, eventType: 'get', file: 'src/segment.py', startPos: 222, endPos: 232, loc: [11, 2, 11, 34], type: 'module', value: null }),
                new Event({ index: 38, eventType: 'get', file: 'src/segment.py', startPos: 244, endPos: 243, loc: [12, 19, 13, 28], type: 'tuple', value: null }),
                new Event({ index: 39, eventType: 'get', file: 'src/segment.py', startPos: 233, endPos: 247, loc: [15, 7, 20, 14], type: 'str', value: 'n/a' })
            ],
            'test/abstract_test': [
                new Event({ index: 4, eventType: 'import', file: 'test/abstract_test.py', startPos: 0, endPos: 15, loc: [7, 9, 8, 17], type: null, value: null }),
                new Event({ index: 6, eventType: 'import', file: 'test/abstract_test.py', startPos: 42, endPos: 50, loc: [17, 9, 18, 24], type: null, value: null }),
                new Event({ index: 22, eventType: 'class_def', file: 'test/abstract_test.py', startPos: 78, endPos: 86, loc: [33, 16, 35, 26], type: null, value: null}),
            ],
            'test/test_segment.py': [
                new Event({ index: 1, eventType: 'import', file: 'test/test_segment.py', startPos: 0, endPos: 15, loc: [10, 20, 11, 21], type: null, value: null }),
                new Event({ index: 3, eventType: 'import', file: 'test/test_segment.py', startPos: 32, endPos: 40, loc: [51, 21, 55, 11], type: null, value: null })
            ]
        }
            
        this.code = new Code({ projectTree: projectTree, pythonCode: pythonCode })
        this.code.pythonEvents = pythonEvents
        for (const pythonFile of eventFileCodes) {
            this.code.parsePythonCode(pythonFile)
        }
        this.pathsToHighlight = new Set(['src'])
        this.eventsToHighlight = new Set([10, 20, 30])
        this.browserView = new BrowserView({ code: this.code,
            actionClickCallback: actionClickCallback.bind(this), changeCallback: changeCallback.bind(this),
            pathsToHighlight: this.pathsToHighlight, eventsToHighlight: this.eventsToHighlight,
            title: 'This is a browser view', closeCallback: closeCallback.bind(this),
            rangeMenuValues: ['12', '25'] })
        this.changeRecorded = false
        this.closeClicked = false

        function actionClickCallback(action, event) {
            this.menuAction = action
            this.menuEvent = event
        }

        function changeCallback() {
            this.changeRecorded = true
        }

        function closeCallback() {
            this.closeClicked = true
        }

    })

    it ('Initial state', () => {

        // Browser view title
        const titleDiv = this.browserView.viewPanel.querySelector('#browser-view-title')
        expect(titleDiv.textContent).toBe('This is a browser view')

        // File selector title: at roor directory
        const fileSelectorTitleDiv = this.browserView.fileSelectorDiv.querySelector('#file-selector-title')
        expect(fileSelectorTitleDiv.textContent).toBe('')

        // No file displayed in the viewer.
        expect(this.browserView.fileViewDiv).toBe(this.browserView.blankFileViewDiv)

        // Verify that a close button is present.
        const closeButton = titleDiv.children[0]
        expect(closeButton instanceof HTMLImageElement).toBe(true)
        this.closeClicked = false
        closeButton.click()
        expect(this.closeClicked).toBe(true)

        // Pre-set range menu values.
        expect(this.browserView.startEventBox.value).toBe('12')
        expect(this.browserView.endEventBox.value).toBe('25')
    })

    it ('File selection', () => {
        const fileSelector = this.browserView.fileSelector
        
        // Select a file in the file browser.
        let filename = 'src/segment.py'
        this.changeRecorded = false
        fileSelector.click(0)
        expect(this.changeRecorded).toBe(true)
        this.changeRecorded = false
        fileSelector.click(3)
        expect(this.changeRecorded).toBe(true)

        let titleDiv = this.browserView.viewPanel.querySelector('#code-display-title')
        expect(titleDiv.textContent).toBe(filename)

        // File display should be populated.
        expect(this.browserView.fileViewDiv).not.toBe(this.browserView.blankFileViewDiv)
        expect(this.browserView.displayedFile).toBe(filename)

        // A second click on the same file should turn off the display.
        this.changeRecorded = false
        fileSelector.click(3)
        expect(this.changeRecorded).toBe(true)
        expect(this.browserView.fileViewDiv).toBe(this.browserView.blankFileViewDiv)
        expect(this.browserView.displayedFile).toBe('')

        // Navigate to test/test_segment.py.
        filename = 'test/test_segment.py'
        fileSelector.click(0)
        fileSelector.click(1)
        fileSelector.click(2)
        expect(this.browserView.fileViewDiv).not.toBe(this.browserView.blankFileViewDiv)
        expect(this.browserView.displayedFile).toBe(filename)
        titleDiv = this.browserView.viewPanel.querySelector('#code-display-title')
        expect(titleDiv.textContent).toBe(filename)

        // Select src/game.py, which has no events.
        fileSelector.click(0)
        titleDiv = this.browserView.fileSelectorDiv.querySelector('#file-selector-title')
        fileSelector.click(0)
        titleDiv = this.browserView.fileSelectorDiv.querySelector('#file-selector-title')
        fileSelector.click(1)
        titleDiv = this.browserView.fileSelectorDiv.querySelector('#file-selector-title')

        expect(this.browserView.fileViewDiv).not.toBe(this.browserView.blankFileViewDiv)
        expect(this.browserView.displayedFile).not.toBe(filename)
        titleDiv = this.browserView.viewPanel.querySelector('#code-display-title')
        expect(titleDiv.textContent).not.toBe(filename)
    })

    it('Events display menu clicks', () => {

        // Click on the events menu, just check that it propagates up to browser view via the file view object.

        // Select src/segment.py
        this.browserView.fileSelector.click(0)
        this.browserView.fileSelector.click(3)
        this.browserView.fileView.selectChar(41)
        this.browserView.fileView.eventsDisplay.eventRows[0].click()
        this.browserView.fileView.eventsDisplay.menuClick('next')
        expect(this.menuEvent instanceof Event).toBe(true)
        expect(this.menuAction).toBe('next')

        // Verify highlighting specs going into the bottom display objects.
        expect(this.browserView.fileSelector.pathsToHighlight).toBe(this.pathsToHighlight)
        expect(this.browserView.fileView.codeDisplay.eventsToHighlight).toBe(this.eventsToHighlight)
        expect(this.browserView.fileView.eventsDisplay.eventsToHighlight).toBe(this.eventsToHighlight)        
    })

    it('No event selection', () => {
        // Disable event selection and verify that the event display panel does not have a menu.

        // Select src/segment.py
        this.browserView.fileSelector.click(0)
        this.browserView.fileSelector.click(3)
        this.browserView.fileView.enableEventSelection = false
        // Click on a character with events.
        this.browserView.fileView.selectChar(43)
        for (const child of this.browserView.fileView.eventsDisplay.eventsDiv.children) {
            expect(child.classList).not.toContain('events-display-menu')
        }
    })

    it('Initialize with selected file', () => {
        // Open a browser with a file selected but no active event table.

        const browserView = new BrowserView({ code: this.code, selectedFile: 'src/segment.py' })
      
        // File selector should have src/segment.py selected.
        const fileSelectorTitleDiv = browserView.viewPanel.querySelector('#file-selector-title')
        expect(fileSelectorTitleDiv.textContent).toBe('src/')
        expect(browserView.fileSelector.selectedTableIndex).toBe(4)

        // Code display should show the code for the file containing the selected event.
        const codeDisplayTitleDiv = browserView.viewPanel.querySelector('#code-display-title')
        expect(codeDisplayTitleDiv.textContent).toBe('src/segment.py')

        // No events table.
        const eventDisplay = browserView.fileView.eventsDisplay
        expect(eventDisplay == null).toBeTrue()
        const eventsDisplayTitleDiv = browserView.viewPanel.querySelector('#events-display-title')
        expect(eventsDisplayTitleDiv == null).toBeTrue()

    }) // Initialize with selected character

    it('Initialize with selected character', () => {
        // Open a browser with an event table active but no occurrence selected.

        const browserView = new BrowserView({ code: this.code, selectedFile: 'src/segment.py', selectedChar: 240 })
      
        // File selector should have src/segment.py selected.
        const fileSelectorTitleDiv = browserView.viewPanel.querySelector('#file-selector-title')
        expect(fileSelectorTitleDiv.textContent).toBe('src/')
        expect(browserView.fileSelector.selectedTableIndex).toBe(4)

        // Code display should show the code for the file containing the selected event.
        const codeDisplayTitleDiv = browserView.viewPanel.querySelector('#code-display-title')
        expect(codeDisplayTitleDiv.textContent).toBe('src/segment.py')

        // Event table should show all events at the same location, with no occurrence marked as selected.
        const eventsDisplayTitleDiv = browserView.viewPanel.querySelector('#events-display-title')
        expect(eventsDisplayTitleDiv.textContent).toContain('get')
        expect(eventsDisplayTitleDiv.textContent).toContain('src/segment.py')
        expect(eventsDisplayTitleDiv.textContent).toContain('(line 4, col 9) ==> (line 5, col 24)')
        // There were 3 instances of this event.
        expect(browserView.fileView.eventsDisplay.events.length).toBe(3)
        expect(browserView.fileView.eventsDisplay.initSelectedEventInde == null).toBeTrue()

    }) // Initialize with selected character

    it('Initialize with selected event', () => {
        // Open a browser with an event occurrence already selected.

        // Selected event: 2nd occurrence of a get event at src/segment.py, index 36.
        // resulting value is an int of 3.
        const browserView = new BrowserView({ code: this.code, selectedEvent: this.code.pythonEvents['src/segment.py'][5] })
      
        // File selector should have src/segment.py selected.
        const fileSelectorTitleDiv = browserView.viewPanel.querySelector('#file-selector-title')
        expect(fileSelectorTitleDiv.textContent).toBe('src/')
        expect(browserView.fileSelector.selectedTableIndex).toBe(4)

        // Code display should show the code for the file containing the selected event.
        const codeDisplayTitleDiv = browserView.viewPanel.querySelector('#code-display-title')
        expect(codeDisplayTitleDiv.textContent).toBe('src/segment.py')

        // Event table should show all events at the same location, with the specific occurrence marked as selected.
        const eventsDisplayTitleDiv = browserView.viewPanel.querySelector('#events-display-title')
        expect(eventsDisplayTitleDiv.textContent).toContain('get')
        expect(eventsDisplayTitleDiv.textContent).toContain('src/segment.py')
        expect(eventsDisplayTitleDiv.textContent).toContain('(line 4, col 9) ==> (line 5, col 24)')
        // There were 3 instances of this event.
        expect(browserView.fileView.eventsDisplay.events.length).toBe(3)
        expect(browserView.fileView.eventsDisplay.initSelectedEventIndex).toBe(36)

    }) // Initialize with selected event

}) // Browser view test