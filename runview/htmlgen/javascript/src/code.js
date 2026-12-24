class Code {

    constructor(args) {
        this.version = null

        // File and directory structure of the project.
        // All come from a JS file created during code analysis.
        this.projectTree = args.projectTree ?? (() => { throw new Error("projectTree is required") })()
        this.projectRoot = this.projectTree[0]
        this.pythonCode = args.pythonCode
        this.eventTypeCodes = args.eventTypeCodes
        this.eventFileCodes = args.eventFileCodes

        // Key to convert line and column numbers to character number.
        this.pythonLineToChar = {}
        for (const pythonFile in this.pythonCode) {
            this.parsePythonCode(pythonFile)
        }

        // Events happening in each Python file.
        this.pythonEvents = {}

        // Directories and files that have events associated with them.
        this.containEvents = new Set()

        // Lookup of events by index, used when an event view browser is launched.
        // Index is 1-based, so pad with a null value.
        this.eventFromIndex = [null]

        // Cache for events mapped onto characters.
        this.eventsByCharCache = {}
    }

    parsePythonCode(pythonFile) {
        // Record the cumulative number of characters before every new line.
        const charCounts = [0]
        let pos = 0
        for (const char of this.pythonCode[pythonFile]) {
            pos += 1
            if (char === '\n') {
               charCounts.push(pos)
            }
        }
        this.pythonLineToChar[pythonFile] = charCounts
    } 
    
    loadEvents(recordedEvents) {
        // Load project file structure and events.

        let recordedEvent, matchingCallEvent, eventType, callIndex, offset, file, startPos, endPos, locStr, data_type, value
        let eventIndex = 0
        let eventIndexFromCallIndex = new Map()

        for (let j = 0; j < recordedEvents.length; j++) {
            recordedEvent = recordedEvents[j]

            // Get all the data from the recorded event structure.
            
            eventType = this.eventTypeCodes[recordedEvent[0]]

            if (eventType == 'post') {
                // func_post events are only used to identify return value and event range of called functions and populate their call events.
                // It is the only recorded event that does not translate to an event object.
                callIndex = recordedEvent[1]
                matchingCallEvent = this.eventFromIndex[eventIndexFromCallIndex.get(callIndex).pop()]
                if (recordedEvent.length > 2) {
                    matchingCallEvent['type'] = recordedEvent[2]
                    if (recordedEvent.length > 3) {
                        matchingCallEvent['value'] = recordedEvent[3]
                    }
                }
                matchingCallEvent['endIndex'] = eventIndex
                
            } else {

                // Every event has a unique chronological index.
                eventIndex++
            
                if (eventType == 'call') {
                    // The 2nd element in func_call is the call identifier.
                    // It is used for matching return values to function calls.
                    callIndex = recordedEvent[1]
                    if (eventIndexFromCallIndex.has(callIndex)) {
                        eventIndexFromCallIndex.get(callIndex).push(eventIndex)
                    } else {
                        eventIndexFromCallIndex.set(callIndex, [eventIndex])
                    }
                    offset = 1
                } else {
                    offset = 0
                }
                
                file = this.eventFileCodes[recordedEvent[1 + offset]]

                // Translate line and column positions to character positions.
                startPos = this.pythonLineToChar[file][recordedEvent[2 + offset]] + recordedEvent[3 + offset]
                endPos = this.pythonLineToChar[file][recordedEvent[4 + offset]] + recordedEvent[5 + offset]

                // Construct a string for displaying the event's location.
                locStr = `<span class="events-table-event-type">${eventType}</span>     |     ${file}     |     ` +
                    `(line ${recordedEvent[2 + offset] + 1}, col ${recordedEvent[3 + offset] + 1}) ==> ` +
                    `(line ${recordedEvent[4 + offset] + 1}, col ${recordedEvent[5 + offset] + 1})`

                // Data type and value, can be null for some event types.
                // For some data types, value is not recorded and is null.
                data_type = null
                value = null
                if (eventType == 'get' && recordedEvent.length > 6) {
                    data_type = recordedEvent[6]
                    if (recordedEvent.length > 7) {
                        value = recordedEvent[7]
                    }
                }

                // Create an event object based on event type.

                const args = { eventType: eventType, index: eventIndex, file: file, startPos: startPos, endPos: endPos,
                    locStr: locStr, type: data_type, value: value }

                const eventObj = new Event(args)                    

                // Data structure linking event indexes back to events.
                this.eventFromIndex.push(eventObj)
        
                // Add this event to the Python file's set of events.
                this.addEvent(eventObj)

            } // not func_post

        } // recordedEvents
       
    } // loadEvents

    addEvent(eventObj) {
        const file = eventObj.file
        
        // Add an event to the code structure.
        if (file in this.pythonEvents) {
            this.pythonEvents[file].push(eventObj)
        } else {
            this.pythonEvents[file] = [eventObj]
        }

        // Remember the file and directory containing this event.
        if (!this.containEvents.has(file)) {
            let eventPath = file
            while (eventPath != '' && !this.containEvents.has(eventPath)) {
                this.containEvents.add(eventPath)
                eventPath = eventPath.substring(0, eventPath.lastIndexOf('/'))
            }
        }

    }

    getEventsByChar(pythonFile) {
        // For every character in the file, collect all the events whose location includes this character.
        // This determines the HTML behavior for that character.

        if (pythonFile in this.eventsByCharCache) {
            return this.eventsByCharCache[pythonFile]
        }
        
        // Initialize an array of empty arrays, one for each character.
        const eventsByChar = Array.from({ length: this.pythonCode[pythonFile].length }, () => []);
        
        if (!(pythonFile in this.pythonEvents)) {
            // File has no associated events.
            return eventsByChar
        }

        // Iterate over all events in the file, and append the event to every character that it covers.
        const events = this.pythonEvents[pythonFile]
        const lineToChar = this.pythonLineToChar[pythonFile]
        
        const seenEvents = new Map()

        for (const event of events) {

            const eventKey = [event.startPos, event.endPos].join(',')

            // Update the event list for every character in the current event.

            if (seenEvents.has(eventKey)) {
                // If the same event (same coordinate) happened before, group the current event together with previous occurrences,
                // keeping the occurrences sorted by index.
                for (let charIdx = event.startPos; charIdx < event.endPos; charIdx++) {
                    const charEventGroup = seenEvents.get(eventKey).get(charIdx)
                    charEventGroup.push(event)
                }
                
            } else {
                // If new event, start a new event group while keeping the event groups ordered by start position in ascending order,
                // then by end position in descending order.
                
                seenEvents.set(eventKey, new Map())
                
                for (let charIdx = event.startPos; charIdx < event.endPos; charIdx++) {
                    const charEvents = eventsByChar[charIdx]
                    const numEventGroups = charEvents.length
                    for (let newEventGroupIdx = 0; newEventGroupIdx <= numEventGroups; newEventGroupIdx++) {
                        if (newEventGroupIdx < numEventGroups) {
                            // Use the first event in the group to get the start and end positions for the group.
                            const groupEvent0 = charEvents[newEventGroupIdx][0]
                            if (event.startPos < groupEvent0.startPos ||
                                (event.startPos == groupEvent0.startPos && event.endPos > groupEvent0.endPos)) {
                                // Add a new event group in the right location based on event span.
                                charEvents.splice(newEventGroupIdx, 0, [event])
                                seenEvents.get(eventKey).set(charIdx, charEvents[newEventGroupIdx])
                                break                            
                            }
                        } else {
                            // This events has the largest span seen so far for events at this character position.
                            charEvents.push([event])
                            seenEvents.get(eventKey).set(charIdx, charEvents[newEventGroupIdx])
                        }
                    }

                } // characters in event
           
            } // New or seen event

        } // events
        
        // Cache so we don't need to wait the next time this file is displayed.
        this.eventsByCharCache[pythonFile] = eventsByChar

        return eventsByChar
    }

} // class Code