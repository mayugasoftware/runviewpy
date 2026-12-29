describe('File View Test', () =>  {

    beforeEach(async () => {
        // Create a code div from a python file and events.

        const projectTree = ['project', ['src_files', 'code1.py', 'code2.py'], ['test_files', ['system_tests', 'test_file_1', 'test_file_1.py']]]
        const pythonFile = 'test_files/system_tests/test_file_1.py'
        const pythonCode = {
            [pythonFile]:
                'Lorem ipsum dolor sit amet, consectetur adipisc\ning el \n it, sed do \neiu\n\nsmod te\n\n\nmpor incididunt\nut labore et dolore magna aliqua. Ut enim ad min\n\n',
        }
        this.code = new Code( {projectTree: projectTree, pythonCode: pythonCode} )
        const event1 = new Event({ eventType: 'get', index: 100, file: pythonFile, startPos: 90, endPos: 91, loc: [7, 9, 8, 24] })
        const event2 = new Event({ eventType: 'set', index: 101, file: pythonFile, startPos: 86, endPos: 97, loc: [17, 9, 18, 24] })
        this.event3 = new Event({ eventType: 'get', index: 102, file: pythonFile, startPos: 86, endPos: 97, loc: [27, 9, 28, 24] })
        const event4 = new Event({ eventType: 'get', index: 103, file: pythonFile, startPos: 88, endPos: 95, loc: [37, 9, 38, 24] })
        const event5 = new Event({ eventType: 'get', index: 103, file: pythonFile, startPos: 109, endPos: 115, loc: [47, 9, 48, 24] })
        this.code.pythonEvents[pythonFile] = [event1, event2, this.event3, event4, event5]
        code.parsePythonCode(pythonFile)

        // Create a fileView objects from the Code object and events.
        this.fileView = new FileView({ code: this.code, pythonFile: pythonFile, enableEventSelection: true,
            eventsMenuClickCallback: eventsMenuClickCallback.bind(this), changeCallback: changeCallback.bind(this) })
        this.callbackAction = null
        this.changeRecorded = false

        function eventsMenuClickCallback(event, action) {
            this.menuEvent = event
            this.menuAction = action
        }

        function changeCallback(event, action) {
            this.changeRecorded = true
        }

    })

    it('Code display clicks', () => {
        // Verify event display behavior after clicking on characters in the code display.

        // Initial state: blank div.
        const blank = this.fileView.blankEventsDiv
        expect(this.fileView.eventsDiv).toBe(blank)

        // Click on the 1-character event.
        // Event should be highlighted in the code display and a table should be shown in the events display.
        this.changeRecorded = false
        this.fileView.selectChar(90)
        expect(this.changeRecorded).toBe(true)
        expect(this.fileView.eventsDiv).not.toBe(blank)
        expect(this.fileView.displayedEventsCoords).toEqual([90, 91])
        expect(this.fileView.codeDisplay.charSpans[90].classList).toContain('text-selected')
        expect(this.fileView.codeDisplay.charSpans[89].classList).not.toContain('text-selected')
        expect(this.fileView.codeDisplay.charSpans[91].classList).not.toContain('text-selected')

        // Click on the same character should turn off the display.
        this.changeRecorded = false
        this.fileView.selectChar(90)
        expect(this.changeRecorded).toBe(true)
        expect(this.fileView.eventsDiv).toBe(blank)
        expect(this.fileView.displayedEventsCoords).toEqual(null)

        // Click on the same character, then on a character in the encompassing event.
        // Should switch from event1 to event2/event3.
        this.changeRecorded = false
        this.fileView.selectChar(90)
        expect(this.changeRecorded).toBe(true)
        expect(this.fileView.eventsDiv).not.toBe(blank)
        expect(this.fileView.displayedEventsCoords).toEqual([90, 91])
        this.fileView.selectChar(87)
        expect(this.fileView.eventsDiv).not.toBe(blank)

        // The whole selected event should be highlighted.
        expect(this.fileView.eventsDiv).not.toBe(blank)
        expect(this.fileView.displayedEventsCoords).toEqual([86, 97])

        // A click anywhere on the selected event should turn off the display.
        this.changeRecorded = false
        this.fileView.selectChar(96)
        expect(this.changeRecorded).toBe(true)
        expect(this.fileView.eventsDiv).toBe(blank)
        expect(this.fileView.displayedEventsCoords).toEqual(null)
    
    }) // Code display clicks

    it('Start with selected event', () => {
        // Open a file view with an events table already populated, and a single occurrence selected.
        const pythonFile = 'test_files/system_tests/test_file_1.py'
        const selectedEvent = this.event3
        this.fileView = new FileView({ code: this.code, pythonFile: pythonFile, selectedEvent: selectedEvent })

        // Two events match the start and end position signature of the selected event,
        // so both should be in the table.
        expect(this.fileView.displayedEventsCoords).toEqual([86, 97])
        expect(this.fileView.eventsDisplay.events.length).toBe(2)
        expect(this.fileView.eventsDisplay.events[0].index).toBe(101)
        expect(this.fileView.eventsDisplay.events[1].index).toBe(102)
        
        // The event with index 102 should be marked as selected.
        expect(this.fileView.eventsDisplay.eventRows.length).toBe(2)
        expect(this.fileView.eventsDisplay.eventRows[0].classList).not.toContain('text-selected')
        expect(this.fileView.eventsDisplay.eventRows[1].classList).toContain('text-selected')

        // The characters in the positions covered by the selected event should be marked as selected.
        for (let i = 86; i < 97; i++) {
            expect(this.fileView.codeDisplay.charSpans[i].classList).toContain('text-selected')
        }
        expect(this.fileView.codeDisplay.charSpans[85].classList).not.toContain('text-selected')
        expect(this.fileView.codeDisplay.charSpans[97].classList).not.toContain('text-selected')
    })

    it('Events display menu clicks', () => {

        // Click on the events menu, and check that it propagates up to the file view object.
        this.fileView.selectChar(87)
        this.fileView.eventsDisplay.eventRows[0].click()
        this.fileView.eventsDisplay.menuClick('start')
        expect(this.menuEvent.eventType).toBe('set')
        expect(this.menuAction).toBe('start')
    })



}) // File view test
