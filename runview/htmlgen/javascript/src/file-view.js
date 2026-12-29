class FileView {
    // Panel containing a code display window and an event table viewer.
    
    constructor(args) {
        // code is a Code object.
        const codeObj = args.code ?? (() => { throw new Error("code is required") })()
        const pythonFile = args.pythonFile ?? (() => { throw new Error("pythonFile is required") })()

        this.lastEventIndex = codeObj.eventFromIndex.length - 1

        // Should be true if this is part of an event selection browser, false if an event viewing browser.
        this.enableEventSelection = args.enableEventSelection ?? true

        // Set of indexes of events to highlight permanently in the code display (e.g., for displaying all events related to a particualar other event).
        this.eventsToHighlight = args.eventsToHighlight ?? new Set()

        // Click on an event menu button: this has to propagate all the way up to the top level.
        this.eventsMenuClickCallback = args.eventsMenuClickCallback

        // Function to report any change in the display to higher-level objects.
        this.changeCallback = args.changeCallback

        // Create a code display for the selected file.
        this.codeDisplay = new CodeDisplay({ code: codeObj, pythonFile: pythonFile, eventsToHighlight: this.eventsToHighlight,
            clickCallback: this.selectChar.bind(this) })

        // A blank div with a message to show when no events are displayed.
        this.blankEventsDiv = this.getBlankEventsDiv()

        // Selected event, if events display needs to be opened with a selected event.
        if (args.selectedEvent != null) {
            // Create an events table with all the events with a start and end signature matching the selected event.
            this.getEventsTable(args.selectedEvent)
        } else {
            // No event specified, open with a blank events display div.
            this.eventsDisplay = null
            this.eventsDiv = this.blankEventsDiv
            this.displayedEventsCoords = null
        }

        this.selectedCharIndex = null
        this.codeDiv = null
        this.resizerDiv = null
        this.viewPanel = this.getViewPanel()
    }

    getEventsTable(selectedEvent) {
        const eventGroups = this.codeDisplay.events[selectedEvent.endPos - 1]
        let events
        for (const eventsToCheck of eventGroups) {
            if (eventsToCheck.includes(selectedEvent)) {
                events = eventsToCheck
                break
            }
        }            
        this.eventsDisplay = new EventsDisplay({ events: events, enableEventSelection: this.enableEventSelection,
            eventsToHighlight: this.eventsToHighlight, menuClickCallback: this.eventDisplayClick.bind(this),
            changeCallback: this.changeCallback, selectedEventIndex: selectedEvent.index, lastEventIndex: this.lastEventIndex })
        this.eventsDiv = this.eventsDisplay.eventsDiv
        this.displayedEventsCoords = [selectedEvent.startPos, selectedEvent.endPos]
        this.codeDisplay.scrollToChar(selectedEvent.startPos)

        // In the code display, mark the characters corresponding to the selected event as selected.
        this.highlightEventCode(selectedEvent)
    }

    getViewPanel() {
        const viewPanel = document.createElement('div')
        viewPanel.classList.add('file-view')
        this.codeDiv = this.codeDisplay.codeDiv
        viewPanel.appendChild(this.codeDiv)

        // Horizontal bar for resizing the code and events displays.
        this.resizerDiv = document.createElement('div')
        this.resizerDiv.addEventListener('mousedown', this.resize.bind(this))
        this.resizerDiv.classList.add('file-view-resizer')
        viewPanel.appendChild(this.resizerDiv)
        
        viewPanel.appendChild(this.eventsDiv)

        return viewPanel
    }

    selectChar(charIndex) {
        // A character was clicked on the in code display.

        this.eventsDiv.remove()
        
        // Tell the container object that there has been a change.
        if (this.changeCallback != null) {
            this.changeCallback()
        }

        // Get events to display.
        const events = this.codeDisplay.events[charIndex].at(-1)

        if (this.displayedEventsCoords === null ||
            events[0].startPos !== this.displayedEventsCoords[0] || events[0].endPos !== this.displayedEventsCoords[1]) {
            // New set of events selected.

            this.removeHighlight()

            // Create a new event table for the selected events.
            this.eventsDisplay = new EventsDisplay({ events: events, enableEventSelection: this.enableEventSelection,
                eventsToHighlight: this.eventsToHighlight, menuClickCallback: this.eventDisplayClick.bind(this),
                changeCallback: this.changeCallback, lastEventIndex: this.lastEventIndex })
            this.eventsDiv = this.eventsDisplay.eventsDiv
            this.displayedEventsCoords = [events[0].startPos, events[0].endPos]
            this.highlightEventCode(events[0])

            this.selectedCharIndex = charIndex

        } else {
            // A second click on the same event turns off the event table.
            this.eventsDiv = this.blankEventsDiv
            this.displayedEventsCoords = null
            // Restore the appearance of characters in the code display.
            for (let i = events[0].startPos; i < events[0].endPos; i++) {
                this.codeDisplay.charSpans[i].classList.remove('text-selected')
                this.codeDisplay.charSpans[i].classList.remove('text-selected-and-highlight')
            }
            this.selectedCharIndex = null
        }

        this.viewPanel.appendChild(this.eventsDiv)

    } // selectChar

    selectEvent(event) {
        this.eventsDiv.remove()
        this.removeHighlight()
        this.getEventsTable(event)
        this.viewPanel.appendChild(this.eventsDiv)
    }

    highlightEventCode(event) {
        for (let i = event.startPos; i < event.endPos; i++) {
            // Highlight the characters of the events being displayed.
            if (this.codeDisplay.charSpans[i].classList.contains('text-highlight')) {
                this.codeDisplay.charSpans[i].classList.add('text-selected-and-highlight')
            } else {
                this.codeDisplay.charSpans[i].classList.add('text-selected')
            }
        }
    }

    removeHighlight() {
        if (this.displayedEventsCoords !== null) {
            // Restore the appearance of characters in events we are not displaying anymore.
            for (let i = this.displayedEventsCoords[0]; i < this.displayedEventsCoords[1]; i++) {
                this.codeDisplay.charSpans[i].classList.remove('text-selected')
                this.codeDisplay.charSpans[i].classList.remove('text-selected-and-highlight')
            }
        }
    }

    eventDisplayClick(event, action) {
        // A menu button was clicked on the in events display: propagate upwards.
        this.eventsMenuClickCallback(event, action)
    }

    getBlankEventsDiv() {
        // Div to display when no events are selected.

        const blankDiv = document.createElement('div')
        blankDiv.classList.add('events-table-blank')
        blankDiv.textContent = 'Select an event to display real-time information.'
        return blankDiv
    }

    resize() {
        // The user is dragging the horizontal bar between the code display and the event table.

        const moveHandler = resizeMouseMove.bind(this)
        document.addEventListener('mousemove', moveHandler)
        document.addEventListener('mouseup', resizeMouseUp)
        
        function resizeMouseMove(e) {
            // Figure out mouse position in % of viewer height.
            const containerRect = this.viewPanel.getBoundingClientRect()
            const relativeY = e.clientY - containerRect.top
            const pct = (relativeY / containerRect.height) * 100

            if (pct >= fileViewMinResize && pct <= 100 - fileViewMinResize) {
                // Adjust relative sizes.
                const gap = parseFloat(window.getComputedStyle(this.viewPanel).gap)
                this.codeDiv.style.flex = '0 0 ' + (e.clientY - gap) + 'px'
            }
        }

        function resizeMouseUp() {
            // Stop resizing.
            document.removeEventListener('mousemove', moveHandler)
            document.removeEventListener('mouseup', resizeMouseUp)
        }
    }

} // class ViewPanel