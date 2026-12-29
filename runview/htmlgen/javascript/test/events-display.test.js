describe('Events Display Test', () =>  {

    it('Get event', () => {

        // Create an events display div from an array of events.
        const pythonFile = '__spec__/data/test_file.py'
        const event1 = new Event({ eventType: 'get', index: 1, file: pythonFile, startPos: 86, endPos: 97, loc: [1, 7, 3, 14], type: 'List' })
        const event2 = new Event({ eventType: 'get', index: 101, file: pythonFile, startPos: 86, endPos: 97, loc: [6, 17, 6, 44], type: 'NoneType' })
        const event3 = new Event({ eventType: 'get', index: 102, file: pythonFile, startPos: 86, endPos: 97, loc: [11, 0, 12, 1], type: 'int', value: '18' })
        const event4 = new Event({ eventType: 'get', index: 103, file: pythonFile, startPos: 86, endPos: 97, loc: [100, 71, 103, 12] })
        const event5 = new Event({ eventType: 'get', index: 104, file: pythonFile, startPos: 86, endPos: 97, loc: [61, 17, 63, 9], type: 'str', value: 'This is a string' })
        const events = [event1, event2, event3, event4, event5]
        const eventsDisplay = new EventsDisplay({ events: events , eventsToHighlight: new Set([102, 1]),
            menuClickCallback: menuClickCallback.bind(this), changeCallback: changeCallback.bind(this),
            selectedEventIndex: 103, lastEventIndex: 104 })
        let menuClickEvent = null
        let menuClickAction = null
        let changeRecorded = false
    
        function menuClickCallback(event, action) {
            menuClickEvent = event
            menuClickAction = action
        }

        function changeCallback() {
            changeRecorded = true
        }

        // Title is based on the first event in the table (all events shown together should have the same location string).
        const eventsTitle = eventsDisplay.eventsDiv.querySelector('#events-display-title')
        expect(eventsTitle.textContent).toBe(`get     |     ${pythonFile}     |     (line 1, col 7) ==> (line 3, col 14)`)
        expect(eventsDisplay.colNames).toEqual(['#', 'Event ID', 'Data Type', 'Value'])
        expect(eventsDisplay.eventRows.length).toBe(5)

        for (let i = 0; i < events.length; i++) {
            const event = events[i]
            const cells = eventsDisplay.eventRows[i].cells
            // Verify table content.
            expect(cells.length).toBe(4)
            expect(cells[0].textContent).toBe((i + 1).toString())
            expect(cells[1].textContent).toBe(event.index.toString())
            if (event.type !== null) {
                expect(cells[2].textContent).toBe(event.type)
            } else {
                expect(cells[2].textContent).toBe('')
            }
            if (event.value !== null) {
                expect(cells[3].textContent).toBe(event.value.toString())
            } else {
                expect(cells[3].textContent).toBe('')
            }
        }

        // Verify event selection.
        expect(eventsDisplay.eventRows[0].classList).not.toContain('text-selected')
        expect(eventsDisplay.eventRows[1].classList).not.toContain('text-selected')
        expect(eventsDisplay.eventRows[2].classList).not.toContain('text-selected')
        expect(eventsDisplay.eventRows[3].classList).toContain('text-selected')
        expect(eventsDisplay.eventRows[4].classList).not.toContain('text-selected')

        // Verify highlighting.
        expect(eventsDisplay.eventRows[0].classList).toContain('text-highlight')
        expect(eventsDisplay.eventRows[1].classList).not.toContain('text-highlight')
        expect(eventsDisplay.eventRows[2].classList).toContain('text-highlight')
        expect(eventsDisplay.eventRows[3].classList).not.toContain('text-highlight')
        expect(eventsDisplay.eventRows[4].classList).not.toContain('text-highlight')

        // Verify changes in table rows when the mouse enters and leaves them.

        eventsDisplay.mouseIn(3)
        expect(eventsDisplay.eventRows[3].classList).toContain('text-mouse-on')
        for (const i of [0, 1, 2, 4]) {
            expect(eventsDisplay.eventRows[i].classList).not.toContain('text-mouse-on')
        }
        eventsDisplay.mouseOut(3)
        for (const i of [0, 1, 2, 3, 4]) {
            expect(eventsDisplay.eventRows[i].classList).not.toContain('text-mouse-on')
        }

        // Clicks on event occurrences in the table.
        
        // Menu items are enabled because the events display opened with a selected event occurrence.
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.fromButton.title).toBe('Set as start index')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.toButton.title).toBe('Set as end index')

        // Downstream events are only available for 'call' events.
        expect([...eventsDisplay.downstreamButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.downstreamButton.title).toBe('')

        // First click on 3rd row.
        changeRecorded = false
        eventsDisplay.click(2)
        expect(changeRecorded).toBe(true)

        // Event3 should be highlighted.
        expect(eventsDisplay.eventRows[2].classList).toContain('text-selected-and-highlight')
        expect(eventsDisplay.selectedEventNum).toBe(2)

        // Menu items should be enabled.
        expect([...eventsDisplay.prevButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.prevButton.title).toBe('Go to previous event')
        expect([...eventsDisplay.nextButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.nextButton.title).toBe('Go to next event')
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.fromButton.title).toBe('Set as start index')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.toButton.title).toBe('Set as end index')

        // Click on a different event. This should remove the highlight from event3 but keep the menu enabled.
        changeRecorded = false
        eventsDisplay.click(4)
        expect(changeRecorded).toBe(true)
        expect(eventsDisplay.eventRows[2].classList).not.toContain('text-selected')
        expect(eventsDisplay.eventRows[4].classList).toContain('text-selected')
        expect(eventsDisplay.selectedEventNum).toBe(4)
        expect([...eventsDisplay.prevButton.classList]).toEqual(['button-img'])
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img'])
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img'])

        // The selected event has the largest (last) index, "next" button should be disabled.
        expect([...eventsDisplay.nextButton.classList]).toEqual(['button-img', 'button-img-disabled'])
       
        // Click on event 1, which has an index of 1, "previous" button should be disabled.
        eventsDisplay.click(0)
        expect([...eventsDisplay.nextButton.classList]).toEqual(['button-img'])
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img'])
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img'])
        expect([...eventsDisplay.prevButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        eventsDisplay.click(4)

        // Second click on the same event, should unselect it and disable the menu.
        changeRecorded = false
        eventsDisplay.click(4)
        expect(changeRecorded).toBe(true)
        expect(eventsDisplay.eventRows[4].classList).not.toContain('text-selected')
        expect(eventsDisplay.selectedEventNum).toBe(-1)
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.fromButton.title).toBe('')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.toButton.title).toBe('')
        expect([...eventsDisplay.downstreamButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.downstreamButton.title).toBe('')
    
        // Clicks on menu buttons after an event is selected. We just verify that it's passed upwards correctly.
        // (Whether or not the button is enabled doesn't matter for this test)

        // Select event3 and simulate menu clicks.
        eventsDisplay.click(2)
        eventsDisplay.showDownstream()
        expect(menuClickEvent).toBe(eventsDisplay.events[2])
        expect(menuClickAction).toBe('downstream')
        eventsDisplay.setStartIndex()
        expect(menuClickEvent).toBe(eventsDisplay.events[2])
        expect(menuClickAction).toBe('start')
        eventsDisplay.setEndIndex()
        expect(menuClickEvent).toBe(eventsDisplay.events[2])
        expect(menuClickAction).toBe('end')

    }) // Menu mouse click

    it('Function call events', () => {
        const pythonFile = '__spec__/data/test_file.py'
        const event1 = new Event({ eventType: 'call', index: 150, file: pythonFile, startPos: 44, endPos: 84, loc: [10, 11, 12, 13], type: 'int', value: '-47', endIndex: 153 })
        const event2 = new Event({ eventType: 'call', index: 642, file: pythonFile, startPos: 44, endPos: 84, loc: [0, 0, 0, 18], type: 'NoneType', value: null, endIndex: 650 })
        const event3 = new Event({ eventType: 'call', index: 888, file: pythonFile, startPos: 44, endPos: 84, loc: [14, 14, 14, 32], type: 'Module', value: null, endIndex: 899 })
        const event4 = new Event({ eventType: 'call', index: 1010, file: pythonFile, startPos: 44, endPos: 84, loc: [30, 59, 30, 82], type: null, value: null, endIndex: null })

        openEvent = null
        openAction = null
        function callback(event, action) {
            openEvent = event
            openAction = action
        }
        eventsDisplay = new EventsDisplay({ events: [event1, event2, event3, event4],  menuClickCallback: null })

        // Call events should have an extra column to indicate whether they returned without throwing an exeption.
        expect(eventsDisplay.colNames).toEqual(['#', 'Event ID', 'Returned', 'Data Type', 'Value'])
        
        expect(this.eventsDisplay.eventRows.length).toBe(4)
        expect(this.eventsDisplay.eventRows[0].cells.length).toBe(5)
        
        // Function returned or caused an exception.
        expect(this.eventsDisplay.eventRows[0].cells[2].textContent).toBe('Yes')
        expect(this.eventsDisplay.eventRows[1].cells[2].textContent).toBe('Yes')
        expect(this.eventsDisplay.eventRows[2].cells[2].textContent).toBe('Yes')
        expect(this.eventsDisplay.eventRows[3].cells[2].textContent).toBe('No')

        // Menu items should be disabled because nothing is selected.
        expect(eventsDisplay.selectedEventNum).toBe(-1)
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.fromButton.title).toBe('')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.toButton.title).toBe('')
        expect([...eventsDisplay.downstreamButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.downstreamButton.title).toBe('')

        // Select an event that successfully returned. All menu buttons should be enabled.
        eventsDisplay.click(1)
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.fromButton.title).toBe('Set as start index')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.toButton.title).toBe('Set as end index')
        expect([...eventsDisplay.downstreamButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.downstreamButton.title).toBe('Show downstream events')

        // Select an event that caused an exception. Downstream events should be disabled.
        eventsDisplay.click(3)
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.fromButton.title).toBe('Set as start index')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.toButton.title).toBe('Set as end index')
        expect([...eventsDisplay.downstreamButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.downstreamButton.title).toBe('')

    }) // Function call events

    it('No data', () => {
        const pythonFile = '__spec__/data/test_file.py'
        const event1 = new Event({ eventType: 'func_def', index: 150, file: pythonFile, startPos: 44, endPos: 84, loc: [10, 34, 10, 52] })
        const event2 = new Event({ eventType: 'func_def', index: 642, file: pythonFile, startPos: 44, endPos: 84, loc: [10, 81, 10, 112] })
        const event3 = new Event({ eventType: 'func_def', index: 888, file: pythonFile, startPos: 44, endPos: 84, loc: [12, 72, 12, 82] })
        const event4 = new Event({ eventType: 'func_def', index: 1010, file: pythonFile, startPos: 44, endPos: 84, loc: [33, 11, 36, 4] })

        openEvent = null
        openAction = null
        function callback(event, action) {
            openEvent = event
            openAction = action
        }
        eventsDisplay = new EventsDisplay({ events: [event1, event2, event3, event4],  menuClickCallback: null })

        // Events without data should only have a row number and an event index.
        expect(eventsDisplay.colNames).toEqual(['#', 'Event ID'])
        
        expect(this.eventsDisplay.eventRows.length).toBe(4)
        expect(this.eventsDisplay.eventRows[0].cells.length).toBe(2)

        // Menu items should be disabled because nothing is selected.
        expect(eventsDisplay.selectedEventNum).toBe(-1)
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.fromButton.title).toBe('')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.toButton.title).toBe('')

        // Select an event. Left and right bracket buttons should be enabled.
        eventsDisplay.click(1)
        expect([...eventsDisplay.fromButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.fromButton.title).toBe('Set as start index')
        expect([...eventsDisplay.toButton.classList]).toEqual(['button-img'])
        expect(eventsDisplay.toButton.title).toBe('Set as end index')
        // Downstream button should be disabled because it only applies to function call events.
        expect([...eventsDisplay.downstreamButton.classList]).toEqual(['button-img', 'button-img-disabled'])
        expect(eventsDisplay.downstreamButton.title).toBe('')

    }) // No data

})
