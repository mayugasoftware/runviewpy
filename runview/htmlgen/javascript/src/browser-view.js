class BrowserView {
    // Panel containing a file selector on the left and a file view with code and events on the right.
    
    constructor(args) {
        // code is a Code object, from which we get the project structure, the code and the events.
        this.code = args.code ?? (() => { throw new Error("code is required") })()
        this.title = args.title ?? null
        this.fileView = null
        this.fileSelector = null
        this.fileSelectorDiv = null
        this.blankFileViewDiv = this.getBlankFileView()
        this.rangeMenu = null
        this.rangeGoButton = null
        this.displayedFile = null

        // Should be true if this is an event selection browser, false if this is an event viewing browser.
        this.enableEventSelection = args.enableEventSelection ?? true

        // Set of directories and files to highlight permanently in the file selector (e.g., for displaying locations of all events related to a particualar other event).
        this.pathsToHighlight = args.pathsToHighlight ?? new Set()

        // Set of indexes of events to highlight permanently in the code display (e.g., for displaying all events related to a particualar other event).
        this.eventsToHighlight = args.eventsToHighlight ?? new Set()

        // Selected event, if browser is created from a specific event.
        this.selectedEvent = args.selectedEvent

        // Values to populate the range menu with on initialization.
        // This is used when navigating between events.
        this.rangeMenuValues = args.rangeMenuValues

        // Selected event, if browser is created from a specific file.
        this.selectedFile = args.selectedFile

        // Create a file view.
        if (this.selectedEvent != null) {
            // If an event is selected, populate it with the selected file, otherwise a blank div.
            this.selectedFile = this.selectedEvent.file
            this.fileView = new FileView({ code: this.code, pythonFile: this.selectedEvent.file,
                enableEventSelection: this.enableEventSelection,
                eventsToHighlight: this.eventsToHighlight, eventsMenuClickCallback: this.eventsMenuClick.bind(this),
                changeCallback: this.changeCallback, selectedEvent: args.selectedEvent })
            this.fileViewDiv = this.fileView.viewPanel
            this.displayedFile = this.selectedEvent.file

        } else if (this.selectedFile != null) {
            // Open with a file, but no event selected.
            this.fileView = new FileView({ code: this.code, pythonFile: this.selectedFile,
                enableEventSelection: this.enableEventSelection,
                eventsToHighlight: this.eventsToHighlight, eventsMenuClickCallback: this.eventsMenuClick.bind(this),
                changeCallback: this.changeCallback })
            this.fileViewDiv = this.fileView.viewPanel
            this.displayedFile = this.selectedFile
            
            if (args.selectedChar != null) {
                this.fileView.selectChar(args.selectedChar)
                this.fileView.codeDisplay.scrollToChar(args.selectedChar)
            }

        } else {
            this.fileView = null
            this.fileViewDiv = this.blankFileViewDiv
        }

        // Click on a menu button: this has to propagate all the way up to the container object.
        this.actionClickCallback = args.actionClickCallback

        // Function to report any change in the display to higher-level objects.
        this.changeCallback = args.changeCallback

        // Function to call when the "close" button is clicked.
        this.closeCallback = args.closeCallback

        // Function to call when the "move to main view" button is clicked.
        this.moveToPrimaryCallback = args.moveToPrimaryCallback

        // Start and end index for showing a range of events.
        this.startEventBox = null
        this.endEventBox = null

        this.viewPanel = null
        this.titleDiv = null
        this.viewPanelInner = null
        this.getViewPanel()
    }

    getViewPanel() {
        
        this.viewPanel = document.createElement('div')
        this.viewPanel.classList.add('browser-view')

        // Create title div if needed. Remember the div for testing.
        this.titleDiv = this.getTitleDiv()
        this.viewPanel.appendChild(this.titleDiv)

        this.viewPanelInner = document.createElement('div')
        this.viewPanelInner.classList.add('browser-view-inner')

        this.fileSelector = new FileSelector({ code: this.code, clickCallback: this.fileSelectorClick.bind(this),
            pathsToHighlight: this.pathsToHighlight, changeCallback: this.changeCallback,
            selectedFile: this.selectedFile })
        this.fileSelectorDiv = this.fileSelector.selectorDiv
        this.viewPanelInner.appendChild(this.fileSelectorDiv)

        // Vertical bar for resizing the file selector and file view.
        const resizer = document.createElement('div')
        resizer.classList.add('browser-view-resizer')
        resizer.addEventListener('mousedown', this.resize.bind(this))
        this.viewPanelInner.appendChild(resizer)
        
        this.viewPanelInner.appendChild(this.fileViewDiv)

        this.viewPanel.appendChild(this.viewPanelInner)

        // Create an event range selector (minimum to maximum index).
        if (this.enableEventSelection) {
            this.rangeMenu = document.createElement('div')
            this.rangeMenu.classList.add('browser-view-range-menu')
            
            const text1Div = document.createElement('div')
            text1Div.textContent = 'Show events between index: '
            this.rangeMenu.appendChild(text1Div)

            // Minimum index
            this.startEventBox = document.createElement('textarea')
            this.startEventBox.classList.add('browser-view-range-menu-textarea')
            this.startEventBox.addEventListener('input', this.rangeValueUpdate.bind(this))
            if (this.rangeMenuValues != null) {
                this.startEventBox.value = this.rangeMenuValues[0]
            }
            this.rangeMenu.appendChild(this.startEventBox)

            const text2Div = document.createElement('div')
            text2Div.textContent = ' and index: '
            this.rangeMenu.appendChild(text2Div)

            // Maximum index
            this.endEventBox = document.createElement('textarea')
            this.endEventBox.classList.add('browser-view-range-menu-textarea')
            this.endEventBox.addEventListener('input', this.rangeValueUpdate.bind(this))
            if (this.rangeMenuValues != null) {
                this.endEventBox.value = this.rangeMenuValues[1]
            }
            this.rangeMenu.appendChild(this.endEventBox)

            // "Launch" button
            this.rangeGoButton = getButtonImg({ name: 'go', title: 'Show events', 
                clickCallback: this.rangeMenuClick.bind(this), enabled: false })
            // Enable if the range boxes are populated with valid values.
            this.rangeValueUpdate()
            this.rangeMenu.appendChild(this.rangeGoButton)

            this.viewPanel.appendChild(this.rangeMenu)
        }
    }

    goToEvent(selectedEvent) {
        // Switch to another event in the same file without constructing a new browser view object.
        this.fileView.selectEvent(selectedEvent)
        this.fileViewDiv = this.fileView.viewPanel
    }

    getTitleDiv() {        
        const titleDiv = document.createElement('div')
        titleDiv.id = 'browser-view-title'
        titleDiv.classList.add('browser-view-title')
        
        if (this.closeCallback != null) {
            // Add "close" button.
            const closeButton = getButtonImg({ name: 'close', title: 'Close', clickCallback: this.closeCallback})
            titleDiv.appendChild(closeButton)
        }

        if (this.moveToPrimaryCallback != null) {
            // Add "Move to main view" button.
            const moveToPrimaryButton = getButtonImg({ name: 'move_to_primary', title: 'Move to primary view', clickCallback: this.moveToPrimaryCallback})
            titleDiv.appendChild(moveToPrimaryButton)
        }

        if (this.title != null) {
            const titleTextDiv = document.createElement('div')
            titleTextDiv.classList.add('browser-view-title-text')
            titleTextDiv.textContent = this.title
            titleDiv.appendChild(titleTextDiv)
        }
        return titleDiv
    }

    async fileSelectorClick(filename) {
        // A file was clicked on the in file selector.

        if (this.displayedFile == filename) {
            return
        }

        this.fileViewDiv.remove()
        
        if (filename != '') {
            // Populate file view with the selected file.
            this.fileView = new FileView({ code: this.code, pythonFile: filename, enableEventSelection: this.enableEventSelection,
                eventsToHighlight: this.eventsToHighlight, eventsMenuClickCallback: this.eventsMenuClick.bind(this),
                changeCallback: this.changeCallback })
            this.fileViewDiv = this.fileView.viewPanel
        } else {
            // Second click on a displayed file: turn off the file viewer.
            this.fileViewDiv = this.blankFileViewDiv
        }

        this.viewPanelInner.appendChild(this.fileViewDiv)
        this.displayedFile = filename
    }

    eventsMenuClick(event, action) {
        // A menu button was clicked on the in events display.
        
        // Populate the text boxes for event ranges.
        if (action == 'start') {
            this.startEventBox.value = event.index
            this.rangeValueUpdate()
        } else if (action == 'end') {
            this.endEventBox.value = event.index
            this.rangeValueUpdate()

        // Requests handled by the main browser object: propagate upwards.
        } else if (action == 'previous' || action == 'next' || action == 'downstream') {
            this.actionClickCallback(action, event)

        } else {
            throw new Error(`Unknown menu action: ${action}`)
        }
    }

    rangeValueUpdate() {
        // Enable the range launch button only when the start and end boxes have valid values.
        // There has to be at least one event between the minimum and maximum index.
        const minIndex = +this.startEventBox.value
        const maxIndex = +this.endEventBox.value
        if (minIndex > 0 && maxIndex >= minIndex + 2) {
            enableButtonImg(this.rangeGoButton)
        } else {
            disableButtonImg(this.rangeGoButton)
        }
    }

    rangeMenuClick() {
        const minIndex = +this.startEventBox.value
        const maxIndex = +this.endEventBox.value
        this.actionClickCallback('range', [minIndex, maxIndex])
    }

    getBlankFileView() {
        // Div to display when no files are selected.

        const blankDiv = document.createElement('div')
        blankDiv.classList.add('file-view-blank')
        blankDiv.textContent = 'Select a file to view code and event information.'
        return blankDiv
    }

    resize() {
        // The user is dragging the vertical bar between the file selector and file view.

        const moveHandler = resizeMouseMove.bind(this)
        document.addEventListener('mousemove', moveHandler)
        document.addEventListener('mouseup', resizeMouseUp)
        
        function resizeMouseMove(e) {
            // Figure out mouse position in % of viewer height.
            const containerRect = this.viewPanel.getBoundingClientRect()
            const relativeX = e.clientX - containerRect.left
            const pct = (relativeX / containerRect.width) * 100

            if (pct >= browserViewMinResize && pct <= 100 - browserViewMinResize) {
                // Adjust relative sizes.
                const gap = parseFloat(window.getComputedStyle(this.viewPanel).gap)
                this.fileSelectorDiv.style.width = (relativeX - (gap / 2)) + 'px'
            }
        }

        function resizeMouseUp() {
            // Stop resizing.
            document.removeEventListener('mousemove', moveHandler)
            document.removeEventListener('mouseup', resizeMouseUp)
        }
    }

} // class ViewPanel