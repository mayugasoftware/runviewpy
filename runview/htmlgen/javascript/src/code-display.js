class CodeDisplay {

    constructor(args) {
        
        // code: A Code object.
        const codeObj = args.code ?? (() => { throw new Error("code is required") })()
        
        // Get code for one of the files in the project.
        this.pythonFile = args.pythonFile ?? (() => { throw new Error("pythonFile is required") })()
        this.code = codeObj.pythonCode[args.pythonFile]
        this.lineBreaks = codeObj.pythonLineToChar[args.pythonFile]
        this.events = codeObj.getEventsByChar(args.pythonFile)
        
        // Callback function for when a character gets clicked on (handled outside this object).
        this.clickCallback = args.clickCallback

        // Set of indexes of events to highlight permanently in the code display
        // (e.g., for displaying all events related to a particualar other event).
        this.eventsToHighlight = args.eventsToHighlight ?? new Set()

        // Each character is displayed in its own span.
        this.charSpans = []
        
        this.codeDiv = this.getCodeDisplayDiv()
    }

    getCodeDisplayDiv() {
       
        const codeDisplayDiv = document.createElement('div')
        codeDisplayDiv.classList.add('code-display')
        
        const titleDiv = this.getTitleDiv()
        codeDisplayDiv.appendChild(titleDiv)

        // Under the title, create side by side divs with line numbers and code.
        const codeDisplayInnerDiv = document.createElement('div')
        codeDisplayInnerDiv.classList.add('code-display-inner')

        // Create div with code.
        const codeDiv = document.createElement('div')

        // Add code character by character.
        for (let charIndex = 0; charIndex < this.code.length; charIndex++) {

            // Every character is its own individual span, with separate hover and click callbacks.
            const charSpan = document.createElement('span')
            charSpan.classList.add('code-without-events')
            charSpan.textContent = this.code[charIndex]
            codeDiv.appendChild(charSpan)
            this.charSpans.push(charSpan)

            const charEvents = this.events[charIndex]
            if (charEvents.length > 0) {
    
                // Highlight characters with events.
                charSpan.classList.add('text-with-events')

                // Callbacks for hovering: Highlight the event with the smallest span that's associated with the character.
                charSpan.addEventListener('mouseenter', () => {
                    this.mouseIn(charIndex)
                })
                charSpan.addEventListener('mouseleave', () => {
                    this.mouseOut(charIndex)
                })

                // Callback for clicking: Pass the character index to the browser engine to display events.
                charSpan.addEventListener('click', () => {
                    this.clickCallback(charIndex)
                })

                // Add border lines at start and end points of events.
                for (const eventGroup of charEvents) {
                    if (charIndex == eventGroup[0].startPos) {
                        charSpan.style.borderLeftWidth = '0.075em'
                        charSpan.style.borderLeftStyle = 'solid'
                        charSpan.style.borderLeftColor = codeEventsBorderColor
                        break
                    }
                    if (charIndex == eventGroup[0].endPos - 1) {
                        charSpan.style.borderRightWidth = '0.075em'
                        charSpan.style.borderRightStyle = 'solid'
                        charSpan.style.borderRightColor = codeEventsBorderColor
                        break
                    }

                } // Character has events

                // Highlight characters that contain events that require highlighting.
                for (const eventGroup of charEvents) {
                    for (const event of eventGroup) {
                        if (this.eventsToHighlight.has(event.index)) {
                            charSpan.classList.add('text-highlight')
                        }
                    }
                }
            }

        } // code characters

        // Create div with line numbers.
        
        // Line number width is based on the largest number it needs to accommodate.
        const lineNumWidth = this.lineBreaks.length.toString().length

        const lineNumDiv = document.createElement('div')
        lineNumDiv.classList.add('code-display-line-nums')

        let lineNumText = ''
        for (let lineNum = 1; lineNum <= this.lineBreaks.length; lineNum++) {
            lineNumText += lineNum.toString().padEnd(lineNumWidth) + ' |   \n'
        }
        lineNumDiv.textContent = lineNumText

        codeDisplayInnerDiv.appendChild(lineNumDiv)
        codeDisplayInnerDiv.appendChild(codeDiv)

        codeDisplayDiv.appendChild(codeDisplayInnerDiv)

        return codeDisplayDiv

    } // getCodeDiv

    getTitleDiv() {
        const titleDiv = document.createElement('div')
        titleDiv.classList.add('section-title')
        titleDiv.id = 'code-display-title'
        titleDiv.textContent = this.pythonFile
        return titleDiv
    }

    mouseIn(charIndex) {
        // Mouse enters a character div that has events associated with it.
        // Style all characters in the last event, which will be the innermost one (smallest span).
        const event = this.events[charIndex].at(-1)[0]
        for (let charPos = event.startPos; charPos < event.endPos; charPos++) {
            this.charSpans[charPos].classList.add('text-mouse-on')
        }
    }

    mouseOut(charIndex) {
        // Mouse leaves a character div that has events associated with it. Remove highligting.
        const events = this.events[charIndex]
        for (let charPos = events[0][0].startPos; charPos < events[0][0].endPos; charPos++) {
            this.charSpans[charPos].classList.remove('text-mouse-on')
        }
    }

    scrollToChar(charIndex) {
        // Make sure a specific character is in the visible part of the display.
        requestAnimationFrame(() => {
            this.charSpans[charIndex].scrollIntoView ({ behavior: 'smooth', block: 'center' })
        })
    }

} // class CodeDisplay