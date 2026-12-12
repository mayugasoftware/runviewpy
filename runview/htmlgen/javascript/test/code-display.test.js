describe('Code Display Test', () =>  {

    it('Code Display', () => {
        // Create a code div from a python file and events.

        const projectTree = ['project', ['src_files', 'code1.py', 'code2.py'], ['test_files', ['system_tests', 'test_file_1', 'test_file_1.py']]]
        const pythonFile = 'test_files/system_tests/test_file_1.py'
        pythonCode = {
            [pythonFile]:
                'Lorem ipsum dolor sit amet, consectetur adipisc\ning el \n it, sed do \neiu\n\nsmod te\n\n\nmpor incididunt\nut labore et dolore magna aliqua. Ut enim ad min\n\n',
        }
        const code = new Code({ projectTree: projectTree, pythonCode: pythonCode})
        const event1 = new Event({ eventType: 'get', index: 100, file: pythonFile, startPos: 90, endPos: 91 })
        const event2 = new Event({ eventType: 'set', index: 101, file: pythonFile, startPos: 86, endPos: 97 })
        const event3 = new Event({ eventType: 'get', index: 102, file: pythonFile, startPos: 86, endPos: 97 })
        const event4 = new Event({ eventType: 'get', index: 103, file: pythonFile, startPos: 88, endPos: 95 })
        const event5 = new Event({ eventType: 'get', index: 104, file: pythonFile, startPos: 109, endPos: 115 })
        code.pythonEvents[pythonFile] = [event1, event2, event3, event4, event5]
        code.parsePythonCode(pythonFile)
        const codeDisplay = new CodeDisplay({ code: code, pythonFile: pythonFile, eventsToHighlight: new Set([100]) })

        // Verify properties of the character divs (there is one for each character).

        const numCharSpans = 150
        expect(codeDisplay.charSpans.length).toBe(numCharSpans)

        // Characters without events.
        expect(codeDisplay.charSpans[85].classList).not.toContain('text-with-events')
        expect(codeDisplay.charSpans[97].classList).not.toContain('text-with-events')

        // Characters with events.
        expect(codeDisplay.charSpans[86].classList).toContain('text-with-events')
        expect(codeDisplay.charSpans[96].classList).toContain('text-with-events')

        // Border at character start and end points.
        const startPoints = [86, 88, 90, 109]
        const endPoints = [90, 94, 96, 114]
        for (i = 0; i < numCharSpans; i++) {
            if (startPoints.includes(i)) {
                expect(codeDisplay.charSpans[i].style.borderLeftColor).toBe(codeEventsBorderColor)
                expect(codeDisplay.charSpans[i].style.borderRightColor).toBe('')
            } else if (endPoints.includes(i)) {
                expect(codeDisplay.charSpans[i].style.borderLeftColor).toBe('')
                expect(codeDisplay.charSpans[i].style.borderRightColor).toBe(codeEventsBorderColor)
            } else {
                expect(codeDisplay.charSpans[i].style.borderLeftColor).toBe('')
                expect(codeDisplay.charSpans[i].style.borderRightColor).toBe('')
            }
        }

        // Verify highlight.
        expect(codeDisplay.charSpans[90].classList).toContain('text-highlight')
        expect(codeDisplay.charSpans[89].classList).not.toContain('text-highlight')
        expect(codeDisplay.charSpans[91].classList).not.toContain('text-highlight')

        // Verify changes in event-related character divs when the mouse enters and leaves them.

        codeDisplay.mouseIn(88)

        // All characters in this character's innermost event should change appearance on hover.
        for (const charSpan of [...codeDisplay.charSpans.slice(0, 86),
             ...codeDisplay.charSpans.slice(97, 109), ...codeDisplay.charSpans.slice(115, 150)]) {
            // No events.
            if (charSpan.dataset.isChar === 'true') {
                expect(charSpan.classList).not.toContain('text-mouse-on')
                expect(charSpan.classList).not.toContain('text-with-events')
            }
        }
        for (const charSpan of codeDisplay.charSpans.slice(88, 95)) {
            // Innermost event related to hovered character.
            expect(charSpan.classList).toContain('text-mouse-on')
            expect(charSpan.classList).toContain('text-with-events')
        }
        for (const charSpan of [...codeDisplay.charSpans.slice(86, 88), ...codeDisplay.charSpans.slice(95, 97)]) {
            // Events related to hovered character but outside the highlighted scope.
            expect(charSpan.classList).not.toContain('text-mouse-on')
            expect(charSpan.classList).toContain('text-with-events')
        }
        for (const charSpan of codeDisplay.charSpans.slice(109, 115)) {
            // An event not related to hovered character.
            expect(charSpan.classList).not.toContain('text-mouse-on')
            expect(charSpan.classList).toContain('text-with-events')
        }

        codeDisplay.mouseOut(88)

        // Event highlighted by hovering should be restored to the default event appearance.
        for (const charSpan of [...codeDisplay.charSpans.slice(0, 86),
             ...codeDisplay.charSpans.slice(97, 109), ...codeDisplay.charSpans.slice(115, 150)]) {
            // No events.
            if (charSpan.dataset.isChar === 'true') {
                expect(charSpan.classList).not.toContain('text-mouse-on')
                expect(charSpan.classList).not.toContain('text-with-events')
            }
        }
        for (const charSpan of [...codeDisplay.charSpans.slice(86, 97), ...codeDisplay.charSpans.slice(109, 115)]) {
            // Events, none are currently hovered.
            expect(charSpan.classList).not.toContain('text-mouse-on')
            expect(charSpan.classList).toContain('text-with-events')
        }

        // An event with only one character.
        codeDisplay.mouseIn(90)
        expect(codeDisplay.charSpans[90].classList).toContain('text-mouse-on')
        for (const charSpan of [...codeDisplay.charSpans.slice(0, 90), ...codeDisplay.charSpans.slice(91, 150)]) {
            if (charSpan.dataset.isChar === 'true') {
                expect(charSpan.classList).not.toContain('text-mouse-on')
            }
        }

    })

})
