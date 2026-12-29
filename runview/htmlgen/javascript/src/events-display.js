class EventsDisplay {

    constructor(args) {
        // events is an array of occurrences of a single event.
        // All elements are Event objects representing occurrences of the same event at different times.

        this.events = args.events ?? (() => { throw new Error("events is required") })()
        this.colNames = null
        this.initSelectedEventIndex = args.selectedEventIndex
        this.eventRows =[]
        this.displayedEvents = []
        this.selectedEventNum = -1

        // Menu buttons for event-specific actions.
        this.prevButton = null
        this.nextButton = null
        this.fromButton = null
        this.toButton = null
        this.downstreamButton = null // For call events

        // Should be true if this is part of an event selection browser, false if an event viewing browser.
        this.enableEventSelection = args.enableEventSelection ?? true

        // Set of indexes of events to highlight permanently in the events table (e.g., for displaying all events related to a particualar other event).
        this.eventsToHighlight = args.eventsToHighlight ?? new Set()

        // Function to report any change in the display to higher-level objects.
        this.changeCallback = args.changeCallback
        
        // Callback function for when an event gets clicked on (handled outside this object).
        this.menuClickCallback = args.menuClickCallback

        // Events that require data type and value columns.
        this.eventTypesWithData = ['get', 'call']

        // Last event, don't enable the 'next' button when it's selected.
        this.lastEventIndex = args.lastEventIndex
        
        this.eventsDiv = this.getEventsDiv()
    }

    getEventsDiv() {
        const eventsDiv = document.createElement('div')
        eventsDiv.classList.add('events-display')
        eventsDiv.appendChild(this.getTitleDiv())
        if (this.enableEventSelection) {
            eventsDiv.appendChild(this.getMenuDiv())
        }
        eventsDiv.appendChild(this.getEventsTable())
        return eventsDiv
    }

    getTitleDiv() {
        const titleDiv = document.createElement('div')
        titleDiv.classList.add('section-title')
        titleDiv.id = 'events-display-title'
        // Construct a string for displaying the event's location.
        const loc = this.events[0].loc
        const locStr = `<span class="events-table-event-type">${this.events[0].eventType}</span>     |     ` +
            `${this.events[0].file}     |     (line ${loc[0]}, col ${loc[1]}) ==> (line ${loc[2]}, col ${loc[3]})`
        titleDiv.innerHTML = locStr
        return titleDiv
    }

    getMenuDiv() {
        const menuDiv = document.createElement('div')
        menuDiv.classList.add('events-display-menu')
        
        // Navigate to previous and nexe events.
        this.prevButton = getButtonImg({ name: 'previous', title: 'Go to previous event',
             clickCallback: this.goToPrevious.bind(this), enabled: false })
        menuDiv.appendChild(this.prevButton)
        this.nextButton = getButtonImg({ name: 'next', title: 'Go to next event',
             clickCallback: this.goToNext.bind(this), enabled: false })
        menuDiv.appendChild(this.nextButton)

        // Populate start or end index for range display with selected event's index.
        this.fromButton = getButtonImg({ name: 'from', title: 'Set as start index',
             clickCallback: this.setStartIndex.bind(this), enabled: false })
        menuDiv.appendChild(this.fromButton)
        this.toButton = getButtonImg({ name: 'to', title: 'Set as end index',
             clickCallback: this.setEndIndex.bind(this), enabled: false })
        menuDiv.appendChild(this.toButton)

        // Show events downstream of selected call event if it returned successfully.
        this.downstreamButton = getButtonImg({ name: 'downstream', title: 'Show downstream events',
            clickCallback: this.showDownstream.bind(this), enabled: false })
        menuDiv.appendChild(this.downstreamButton)

        return menuDiv
    }

    getEventsTable() {
        // A table of all the occurrences of an event.

        const tableDiv = document.createElement('div')
        tableDiv.classList.add('events-display-inner')

        const table = document.createElement('table')
        table.classList.add('events-table')
        const tableBody = document.createElement('tbody')

        // Create the header row.
        const tableHead = document.createElement('thead')
        tableHead.classList.add('events-table-header')
        const headerRow = document.createElement('tr')
        this.colNames = ['#', 'Event ID']
        
        // Only some events require columns related data type and value.
        let addReturned = false
        const addTypeAndValue = this.eventTypesWithData.includes(this.events[0].eventType)
        if (addTypeAndValue) {
            
            // Boolean for function calls indicating if they returned without throwing an exception.
            if (this.events[0].eventType == 'call') {
                this.colNames.push('Returned')
                addReturned = true
            }
            
            this.colNames.push('Data Type')
            this.colNames.push('Value')
        }

        for (const colName of this.colNames) {
            const th = document.createElement('th')
            th.classList.add('events-table-cell')
            th.textContent = colName
            headerRow.appendChild(th)
        }
        tableHead.appendChild(headerRow)
        table.appendChild(tableHead)

        // Populate the table with a row for each event occurrence.
        let eventNum = 0
        for (const event of this.events) {

            const row = document.createElement('tr')

            // Color odd-numbered rows in off-white.
            if (eventNum % 2 == 1) {
                row.classList.add('events-table-even-row')
            }
            
            // Occurrence number
            const numTd = document.createElement('td')
            numTd.classList.add('events-table-cell')
            numTd.textContent = eventNum + 1
            row.appendChild(numTd)

            // Event index (larger index = later occurrence)
            const indexTd = document.createElement('td')
            indexTd.classList.add('events-table-cell')
            indexTd.textContent = event.index
            row.appendChild(indexTd)

            // Data type (if available)
            if (addTypeAndValue) {

                // True/False for function calls returning successfully.
                if (addReturned) {
                    const returnedTd = document.createElement('td')
                    returnedTd.classList.add('events-table-cell')
                    const returnedText = document.createElement('div')
                    returnedText.textContent = event.endIndex != null ? 'Yes' : 'No'
                    const returnedDiv = document.createElement('div')
                    returnedDiv.classList.add('events-table-cell-returned')
                    returnedDiv.appendChild(returnedText)
                    returnedTd.appendChild(returnedDiv)
                    row.appendChild(returnedTd)
                }

                const dataTypeTd = document.createElement('td')
                dataTypeTd.classList.add('events-table-cell')
                dataTypeTd.textContent = event.type
                row.appendChild(dataTypeTd)

                // Data value (if available)
                const valueTd = document.createElement('td')
                valueTd.classList.add('events-table-cell')
                if (event.value !== null) {
                    valueTd.textContent = event.value
                }
                row.appendChild(valueTd)
            }

            // Highlight the row if it contain an event that requires highlighting.
            if (this.eventsToHighlight.has(event.index)) {
                row.classList.add('text-highlight')
            }

            if (this.enableEventSelection) {
                // Callbacks for mouse over rows.
                const eventNumValue = eventNum
                row.addEventListener('mouseenter', () => {
                    this.mouseIn(eventNumValue)
                })
                row.addEventListener('mouseleave', () => {
                    this.mouseOut(eventNumValue)
                })

                // Callback for clicking on an individual event in the table.
                row.addEventListener('click', () => {
                    this.click(eventNumValue)
                })
            }
            
            tableBody.appendChild(row);
            this.eventRows.push(row)

            this.displayedEvents.push(event)
            eventNum += 1
        }

        // If an event is selected on initialization, find its row in the table and adjust its appearance.
        let tableIndex = -1
        if (this.initSelectedEventIndex != null) {
            for (let i = 0; i < this.events.length; i++) {
                if (this.events[i].index == this.initSelectedEventIndex) {
                    tableIndex = i
                    break
                }
            }
            if (tableIndex == -1) {
                throw new Error(`Event ${this.initSelectedEventIndex} not found in events table`)
            }
            this.markSelected(tableIndex)
            this.selectedEventNum = tableIndex
            this.enableMenu()

            requestAnimationFrame(() => {
              this.eventRows[tableIndex].scrollIntoView ({ behavior: 'smooth', block: 'nearest' })
            })
        }
        
        table.appendChild(tableBody)
        tableDiv.appendChild(table)
        
        return tableDiv

    } // getEventsTable

    mouseIn(eventNum) {
        // Mouse enters a row in the event table.
        this.eventRows[eventNum].classList.add('text-mouse-on')
    }

    mouseOut(eventNum) {
        // Mouse leaves a row in the event table.
        this.eventRows[eventNum].classList.remove('text-mouse-on')
    }

    click(eventNum) {
        // Click on an event.

        if (this.changeCallback != null) {
            this.changeCallback()
        }

        if (this.selectedEventNum > -1) {
            // Remove the highlighting from whatever occurrence was selected before.
            this.eventRows[this.selectedEventNum].classList.remove('text-selected')
            this.eventRows[this.selectedEventNum].classList.remove('text-selected-and-highlight')
        }

        if (this.selectedEventNum != eventNum) {
            // New event selected: highlight the event and enable the menu.
            this.markSelected(eventNum)
            this.selectedEventNum = eventNum
            this.enableMenu()
        
        } else {
            // A second click on the same event removes the highlighting and disables the menu.
            this.selectedEventNum = -1
            this.disableMenu()
        }
    }

    markSelected(eventNum) {
        if (this.eventRows[eventNum].classList.contains('text-highlight')) {
            this.eventRows[eventNum].classList.add('text-selected-and-highlight')
        } else {
            this.eventRows[eventNum].classList.add('text-selected')
        }
    }

    enableMenu() {
        this.disableMenu()
        
        const selectedEvent = this.displayedEvents[this.selectedEventNum]
        // Activate menu buttons when an event is selected.
        if (selectedEvent.index > 1) {
            enableButtonImg(this.prevButton)
        }
        if (selectedEvent.index < this.lastEventIndex) {
            enableButtonImg(this.nextButton)
        }
        enableButtonImg(this.fromButton)
        enableButtonImg(this.toButton)
        
        if (selectedEvent.eventType == 'call' && selectedEvent.endIndex != null) {        
            enableButtonImg(this.downstreamButton)
        }
    }

    disableMenu() {
        // Disable menu buttons when an event is unselected.
        disableButtonImg(this.prevButton)
        disableButtonImg(this.nextButton)
        disableButtonImg(this.fromButton)
        disableButtonImg(this.toButton)
        disableButtonImg(this.downstreamButton)
    }

    // Callbacks for clicks on different menu buttons.

    goToPrevious() {
        this.menuClick('previous')
    }

    goToNext() {
        this.menuClick('next')
    }

    setStartIndex() {
        this.menuClick('start')
    }

    setEndIndex() {
        this.menuClick('end')
    }

    showDownstream() {
        this.menuClick('downstream')
    }

    menuClick(action) {
        const selectedEvent = this.displayedEvents[this.selectedEventNum]
        this.menuClickCallback(selectedEvent, action)
    }

} // class EventDisplay