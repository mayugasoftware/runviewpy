describe('Code Test', () =>  {

    beforeEach(() => {
        this.projectTree = ['project', ['src_files', 'code1.py', 'code2.py'], ['test_files', ['system_tests', 'test_file_1', 'test_file_1.py']]]
        this.file1 = 'test_files/system_tests/test_file_1.py'
        this.file2 = 'test_files/system_tests/test_file_2.py'
        this.pythonCode = {
            [this.file1]:
                'Lorem ipsum dolor sit amet, consectetur adipisc\ning el \n it, sed do \neiu\n\nsmod te\n\n\nmpor incididunt\nut labore et dolore magna aliqua. Ut enim ad min\n\n',
            [this.file2]:
                'Once upon a midnight dreary, while I pondered, weak and weary,\nOver many a quaint and curious volume of forgotten lore—'
        }
    })

    it ('Parse Python Code', () => {
        const code = new Code( { projectTree: this.projectTree, pythonCode: this.pythonCode })
        code.parsePythonCode(this.file1)
        expect(code.pythonLineToChar[this.file1]).toEqual([0, 48, 56, 69, 73, 74, 82, 83, 84, 100, 149, 150])
    })
 
    it('Load Events', () => {

        // Events recorded during code analysis.
        recordedEvents = [
            [0,0,0,4,0,6,'int','5'], [0,0,3,0,5,6,'str',''], // file1: two get operations
            [3,12,0,4,3,4,33], [4,0,7,7,7,44], [5,12,'bool','False'], // file1: Call with explicit return
            [1,0,0,0,1,22], // file1: set
            [1,1,1,4,1,17], // file2: set
            [3,78,1,0,32,1,11], [5,78], // file2: Call and implicit return
            [3,100,1,1,3,1,18], // file2: Call without return (caused exception)
        ]

        const eventTypeCodes = ['get', 'set', 'something', 'call', 'return', 'post']
        const eventFileCodes = [file1, file2]

        // Create a code object from the original Python code and the recorded events.
        const code = new Code({ projectTree: this.projectTree, pythonCode: this.pythonCode,
             eventTypeCodes: eventTypeCodes, eventFileCodes: eventFileCodes})
        code.loadEvents(recordedEvents)

        expect(code.projectTree).toEqual(this.projectTree)
        expect(code.projectRoot).toBe(this.projectTree[0])

        // Verify event objects.
        expect(Object.keys(code.pythonEvents)).toEqual([this.file1, this.file2])
        expect(code.pythonEvents[this.file1].length).toBe(5)
        expect(code.pythonEvents[this.file2].length).toBe(3)

        const get_1 = code.pythonEvents[this.file1][0]
        const get_2 = code.pythonEvents[this.file1][1]
        const call_1 = code.pythonEvents[this.file1][2]
        const return_1 = code.pythonEvents[this.file1][3]
        const set_1 = code.pythonEvents[this.file1][4]
        const set_2 = code.pythonEvents[this.file2][0]
        const call_2 = code.pythonEvents[this.file2][1]
        const call_3 = code.pythonEvents[this.file2][2]
        
        expect(get_1.index).toBe(1)
        expect(get_1.file).toEqual(this.file1)
        expect(get_1.startPos).toEqual(4)
        expect(get_1.endPos).toEqual(6)
        expect(get_1.locStr.includes('get')).toBe(true)
        expect(get_1.locStr.includes(`     |     ${this.file1}     |     (line 1, col 5) ==> (line 1, col 7)`)).toBe(true)
        expect(get_1.type).toBe('int')
        expect(get_1.value).toBe('5')

        expect(get_2.index).toBe(2)
        expect(get_2.file).toEqual(this.file1)
        expect(get_2.startPos).toEqual(69)
        expect(get_2.endPos).toEqual(80)
        expect(get_2.type).toBe('str')
        expect(get_2.value).toBe('')

        expect(call_1.index).toBe(3)
        expect(call_1.file).toEqual(this.file1)
        expect(call_1.startPos).toEqual(76)
        expect(call_1.endPos).toEqual(106)
        expect(call_1.locStr.includes('call')).toBe(true)
        expect(call_1.locStr.includes(`     |     ${this.file1}     |     (line 5, col 4) ==> (line 5, col 34)`)).toBe(true)
        expect(call_1.type).toBe('bool')
        expect(call_1.value).toBe('False')
        expect(call_1.endIndex).toBe(4)

        expect(return_1.index).toBe(4)
        expect(return_1.file).toEqual(this.file1)
        expect(return_1.startPos).toEqual(90)
        expect(return_1.endPos).toEqual(127)
        expect(return_1.locStr.includes('return')).toBe(true)
        expect(return_1.locStr.includes(`     |     ${this.file1}     |     (line 8, col 8) ==> (line 8, col 45)`)).toBe(true)
        expect(return_1.type).toBe(null)
        expect(return_1.value).toBe(null)
        expect(return_1.endIndex).toBe(null)

        expect(set_1.index).toBe(5)
        expect(set_1.file).toEqual(this.file1)
        expect(set_1.startPos).toEqual(0)
        expect(set_1.endPos).toEqual(70)
        expect(set_1.type).toBe(null)
        expect(set_1.value).toBe(null)

        expect(set_2.index).toBe(6)
        expect(set_2.file).toEqual(this.file2)
        expect(set_2.startPos).toEqual(67)
        expect(set_2.endPos).toEqual(80)
        expect(set_2.locStr.includes('set')).toBe(true)
        expect(set_2.locStr.includes(`     |     ${this.file2}     |     (line 2, col 5) ==> (line 2, col 18)`)).toBe(true)
        expect(set_2.type).toBe(null)
        expect(set_2.value).toBe(null)

        expect(call_2.index).toBe(7)
        expect(call_2.file).toEqual(this.file2)
        expect(call_2.startPos).toEqual(32)
        expect(call_2.endPos).toEqual(74)
        expect(call_2.type).toBe(null)
        expect(call_2.value).toBe(null)
        expect(call_2.endIndex).toBe(7) // Nothing recorderd between call and return.

        expect(call_3.index).toBe(8)
        expect(call_3.file).toEqual(this.file2)
        expect(call_3.startPos).toEqual(66)
        expect(call_3.endPos).toEqual(81)
        expect(call_3.type).toBe(null) // Function call caused an exception, so no return type or value
        expect(call_3.value).toBe(null)
        expect(call_3.endIndex).toBe(null) // Function call did not end peacefully, no no end index

        // All directories and files that are associated with events.
        expect(code.containEvents).toEqual(new Set(['test_files', 'test_files/system_tests', this.file1, this.file2]))

    }) // Load events

     it('Get events by character', () => {
        
        // Load a Python file.
        const code = new Code({ projectTree: this.projectTree, pythonCode: this.pythonCode })

        // Assign a number of events to the file.
        const event1 = new Event({ eventType: 'get', index: 15, file: this.file1, startPos: 89, endPos: 99 })
        const event2 = new Event({ eventType: 'set', index: 17, file: this.file1, startPos: 4, endPos: 15 })
        const event3 = new Event({ eventType: 'get', index: 25, file: this.file1, startPos: 89, endPos: 99 })
        const event4 = new Event({ eventType: 'get', index: 28, file: this.file1, startPos: 89, endPos: 99 })
        const event5 = new Event({ eventType: 'return', index: 55, file: this.file1, startPos: 94, endPos: 120 }) // multiline
        const event6 = new Event({ eventType: 'get', index: 102, file: this.file1, startPos: 74, endPos: 85 })
        const event7 = new Event({ eventType: 'get', index: 107, file: this.file1, startPos: 74, endPos: 79 })
        const event8 = new Event({ eventType: 'get', index: 136, file: this.file1, startPos: 74, endPos: 82 })
        code.pythonEvents[file1] = [event1, event2, event3, event4, event5, event6, event7, event8]

        let eventsByChar = code.getEventsByChar(this.file1)
        expect(eventsByChar.length).toBe(150)

        // Start of file to start of event 2.
        for (let i = 0; i < 4; i++) {
            expect(eventsByChar[i]).toEqual([])
        }
        // Event 2
        for (let i = 4; i < 15; i++) {
            expect(eventsByChar[i]).toEqual([[event2]])
        }
        // End of event 2 to start of event 6
        for (let i = 15; i < 74; i++) {
            expect(eventsByChar[i]).toEqual([])
        }
        // Events 6, 7, 8 (but not 9 which is hidden). event8 before event7 because of end position.
        for (let i = 74; i < 79; i++) {
            expect(eventsByChar[i]).toEqual([[event6], [event8], [event7]])
        }
        // Events 6, 8
        for (let i = 79; i < 82; i++) {
            expect(eventsByChar[i]).toEqual([[event6], [event8]])
        }
        // Event 6
        for (let i = 82; i < 85; i++) {
            expect(eventsByChar[i]).toEqual([[event6]])
        }
        // End of event 6 to start of events 1, 3, 4
        for (let i = 85; i < 89; i++) {
            expect(eventsByChar[i]).toEqual([])
        }
        // Start of events 1, 3, 4 to start of event 5
        // Event3 should appear before event 4, even though it was processed after event4, because it has a smaller index.
        for (let i = 89; i < 94; i++) {
            expect(eventsByChar[i]).toEqual([[event1, event3, event4]])
        }
        // Start of event 5 to end of events 1, 3, 4
        for (let i = 94; i < 99; i++) {
            expect(eventsByChar[i]).toEqual([[event1, event3, event4], [event5]])
        }
        // End of events 1, 3, 4 to end of event 5
        for (let i = 99; i < 120; i++) {
            expect(eventsByChar[i]).toEqual([[event5]])
        }
        // End of event 5 to end of file.
        for (let i = 120; i < 150; i++) {
            expect(eventsByChar[i]).toEqual([])
        }

        // Verify that events for each character are ordered by ascending start position.
        const a = new Event({ eventType: 'get', index: 100, file: this.file2, startPos: 86, endPos: 95 })
        const b = new Event({ eventType: 'set', index: 101, file: this.file2, startPos: 85, endPos: 96 })
        const c = new Event({ eventType: 'get', index: 102, file: this.file2, startPos: 85, endPos: 96 })
        const d = new Event({ eventType: 'get', index: 103, file: this.file2, startPos: 87, endPos: 94 })
        code.pythonEvents[this.file2] = [a, b, c, d]
        eventsByChar = code.getEventsByChar(this.file2)
        expect(eventsByChar[90]).toEqual([[b, c], [a], [d]])
    
    }) // Get events by character

})
