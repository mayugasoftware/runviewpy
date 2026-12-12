class FileSelector {
    // Panel containing a file browser, starting from the project root.
    
    constructor(args) {
        // code: A Code object, which should contain files, an array represents the entire content of the project.
        // Each element is a string (file) or another array with more arrays and strings (directory).
        // Directories are arrays with the directory name as the first element.
        // clickCallback: A function to handle clicking on filenames.
        const codeObj = args.code ?? (() => { throw new Error("code is required") })()
        this.projectTree = codeObj.projectTree
        this.clickCallback = args.clickCallback

        // Set of directories and files to highlight permanently in the file selector 
        // (e.g., for displaying locations of all events related to a particualar other event).
        this.pathsToHighlight = args.pathsToHighlight ?? new Set()

        // Change notification callback: passed to the file selector so if can tell the main app to remove
        // an event browser display if a new file is selected.
        this.changeCallback = args.changeCallback

        // Initialization with a selected file, if null start at root directory.
        if (args.selectedFile != null) {
            const parts = args.selectedFile.split('/')
            this.currDir = [...parts.slice(0, -1)]
            
            // Find the array representing the directory containing the selected file.
            this.displayedDirArray = this.projectTree
            this.parentDirs = [this.projectTree]
            for (let i = 0; i < this.currDir.length; i++) {
                for (let j = 1; j <= this.displayedDirArray.length; j++) {
                    if (this.displayedDirArray[j] instanceof Array && this.displayedDirArray[j][0] == this.currDir[i]) {
                        this.parentDirs.push(this.displayedDirArray[j])
                        this.displayedDirArray = this.displayedDirArray[j]
                        break
                    }
                    if (j == this.displayedDirArray.length) {
                        throw new Error(`Error parsing selected file: ${args.selectedFile}`)
                    }
                }
            }
            
            // Remember parent directory for when the "up" button is clicked.
            this.parentDirs.pop()
            
            // Remember where the selected file is so it remains highlighted if we move in and out.
            this.selectedFileDir = this.displayedDirArray

            // Find the index of the selected file in the directory table.
            const basename = parts[parts.length - 1]
            for (let i = 1; i <= this.displayedDirArray.length; i++) {
                if (this.displayedDirArray[i] == basename) {
                    // If at root dir, there's one fewer rows because no "up" button.
                    this.selectedTableIndex = i + 1 - Number(this.displayedDirArray === this.projectTree)
                    break
                }
                if (i == this.displayedDirArray.length) {
                    throw new Error(`Error parsing selected file: ${args.selectedFile}`)
                }
            }

        } else {
            // The root directory name is projectTree[0], and the directory tree is projectTree[1].
            this.currDir = []
            this.parentDirs = []
            this.displayedDirArray = this.projectTree
            this.selectedTableIndex = -1
            this.selectedFileDir = ''
        }
        
        this.tableEntries = []
        this.containEvents = codeObj.containEvents

        this.selectorDiv = this.getSelectorDiv()
    }

    getSelectorDiv() {
        const selectorDiv = document.createElement('div')
        selectorDiv.classList.add('file-selector')

        // Construct and display path to currently shown directory.
        const titleDiv = this.getTitleDiv()
        selectorDiv.appendChild(titleDiv)

        const dirTable = this.getDirTable()
        selectorDiv.appendChild(dirTable)
        
        return selectorDiv

    } // getSelectorDiv

    getTitleDiv() {
        const titleDiv = document.createElement('div')
        titleDiv.classList.add('section-title')
        titleDiv.id = 'file-selector-title'
        titleDiv.textContent = this.getFullDirPath()
        return titleDiv
    }

    getDirTable() {
        // Construct a table with listings of directories and files.

        const table = document.createElement('table')
        table.classList.add('file-selector-table')
        const tableBody = document.createElement('tbody')

        this.tableEntries = []
        let rowNum = 0
        let row

        // Add home button for project root.  
        row = document.createElement('tr')
        row.classList.add('file-selector-table-row')

        const rootIconTd = document.createElement('td')
        rootIconTd.classList.add('file-selector-icon')
        const rootIcon = document.createElement('img')
        rootIcon.classList.add('button-img')
        rootIcon.title = 'Go to home directory'
        rootIcon.src = 'images/home.png'
        rootIconTd.appendChild(rootIcon)
        row.appendChild(rootIconTd)
        this.tableEntries.push(rootIcon)
        tableBody.appendChild(row)

        // If we are not in the root directory, show a parent directory link.
        if (this.displayedDirArray !== this.projectTree) {

            row = document.createElement('tr')
            row.classList.add('file-selector-table-row')

            // Add parent directory.
            const parentIconTd = document.createElement('td')
            parentIconTd.classList.add('file-selector-icon')
            const parentIcon = document.createElement('img')
            parentIcon.classList.add('button-img')
            parentIcon.title = 'Go to parent directory'
            parentIcon.src = 'images/parent.png'
            parentIconTd.appendChild(parentIcon)
            row.appendChild(parentIconTd)
            tableBody.appendChild(row)
            this.tableEntries.push(parentIcon)
            rowNum = 1
        }

        // Display the content of the directory.
        for (const entry of this.displayedDirArray.slice(1)) {
            
            row = document.createElement('tr')
            row.classList.add('file-selector-table-row')
            // Color odd-numbered rows in off-white.
            if (rowNum % 2 == 1) {
                row.classList.add('file-selector-table-even-row')
            }
            
            const iconTd = document.createElement('td')
            iconTd.classList.add('file-selector-icon')
            const icon = document.createElement('img')
            icon.classList.add('button-img')
            
            const entryName = document.createElement('td')
            entryName.id = `row${rowNum}`

            if (Array.isArray(entry)) {
                // Diretory
                entryName.textContent = entry[0]
                icon.src = 'images/dir.png'
                let dirStr = entry[0]
                if (this.currDir.length > 0) {
                    dirStr = this.currDir.join('/') + '/' + dirStr
                }
                if (this.containEvents.has(dirStr)) {
                    entryName.classList.add('text-with-events')
                }
                if (this.pathsToHighlight.has(dirStr)) {
                    entryName.classList.add('text-highlight')
                }
                
            } else if (typeof entry === 'string') {
                // File
                entryName.textContent = entry
                icon.src = 'images/file.png'
                var fileStr
                if (this.currDir.length == 0) {
                    fileStr = entry // in root dir
                } else {
                    fileStr = this.currDir.join('/') + '/' + entry // relative path
                }
                if (this.containEvents.has(fileStr)) {
                    entryName.classList.add('text-with-events')
                }
                if (this.pathsToHighlight.has(fileStr)) {
                    entryName.classList.add('text-highlight')
                }

            } else {
                throw new Error('Could not parse directory structure')
            }
            
            // Populate the table row.
            iconTd.appendChild(icon)
            row.appendChild(iconTd)
            row.appendChild(entryName)
            this.tableEntries.push(entryName)
            rowNum++

            tableBody.appendChild(row)

        } // Entries in dir

        // Add callbacks for table rows.
        for (let i = 0; i < this.tableEntries.length; i++) {
            const tableEntry = this.tableEntries[i]

            // Hovering: Highlight the entry being hovered on.
            if (tableEntry.textContent != '') {
                // Hovering on file or directory names.
                tableEntry.addEventListener('mouseenter', () => {
                    tableEntry.classList.add('text-mouse-on')
                })
                tableEntry.addEventListener('mouseleave', () => {
                    tableEntry.classList.remove('text-mouse-on')
                })
            } else {
                // Hovering on icons.
                tableEntry.addEventListener('mouseenter', () => {
                    tableEntry.classList.add('button-img-mouse-on')
                })
                tableEntry.addEventListener('mouseleave', () => {
                    tableEntry.classList.remove('button-img-mouse-on')
                })                
            }

            // Callback for clicking. -1 represents the home button.
            const clickRowNum = i - 1
            tableEntry.addEventListener('click', () => this.click(clickRowNum))
        }

        // If a file is selected, restore the highlighting.
        if (this.selectedTableIndex > -1 && this.selectedFileDir === this.displayedDirArray) {
            if (this.tableEntries[this.selectedTableIndex].classList.contains('text-highlight')) {
                this.tableEntries[this.selectedTableIndex].classList.add('text-selected-and-highlight')
            } else {
                this.tableEntries[this.selectedTableIndex].classList.add('text-selected')
            }
        
            // Make sure the selected file is in the visible area.
            requestAnimationFrame(() => {
                if (this.selectedTableIndex > -1) { // Check again to prevent race conditions during testing
                    this.tableEntries[this.selectedTableIndex].scrollIntoView ({ behavior: 'smooth', block: 'nearest' })
                }
            })
        }

        table.appendChild(tableBody)
        return table
        
    } // getDirTable

    click(rowNum) {
        // Callback for clicks on directories or files.

        let reload = false
        const isRoot = this.displayedDirArray === this.projectTree

        // Tell the main app to remove any existing event view browser.
        if (this.changeCallback != null) {
            this.changeCallback()
        }

        if (rowNum == -1) {
            // Navigating to root directory.
            this.displayedDirArray = this.projectTree
            this.parentDirs = []
            this.currDir = []
            reload = true

        } else if (!isRoot && rowNum == 0) {
            // Navigating to parent directory.
            this.displayedDirArray = this.parentDirs.pop()
            this.currDir.pop()
            reload = true

        } else {
            // Click on one of the members of the displayed directory.

            const dirIndex = rowNum + Number(isRoot)
            const clickedOn = this.displayedDirArray[dirIndex]
            if (Array.isArray(clickedOn)) {
                // Click on a directory: replace the display with a display of the selected directory.

                this.parentDirs.push(this.displayedDirArray)
                this.displayedDirArray = clickedOn
                this.currDir.push(this.displayedDirArray[0])
                reload = true

            } else {
                // Click on a filename: handled outside this object.

                // Remove highlighting if anything was selected previously.
                if (this.selectedFileDir === this.displayedDirArray && this.selectedTableIndex > -1) {
                    this.tableEntries[this.selectedTableIndex].classList.remove('text-selected')
                    this.tableEntries[this.selectedTableIndex].classList.remove('text-selected-and-highlight')
                }

                let filename
                if (this.selectedFileDir === this.displayedDirArray && this.selectedTableIndex != -1 &&
                    this.tableEntries[this.selectedTableIndex].textContent == clickedOn) {
                    // A second click on the displayed file turns it off.
                    filename = ''
                    this.selectedTableIndex = -1
                } else {
                    // New file selected.
                    filename = this.getFullDirPath() + clickedOn
                    this.selectedTableIndex = rowNum + 1
                    if (this.tableEntries[this.selectedTableIndex].classList.contains('text-highlight')) {
                        this.tableEntries[this.selectedTableIndex].classList.add('text-selected-and-highlight')
                    } else {
                        this.tableEntries[this.selectedTableIndex].classList.add('text-selected')
                    }
                    this.selectedFileDir = this.displayedDirArray
                }

                // Let the parent know about the click.
                if (this.clickCallback !== null) {
                    this.clickCallback(filename)
                }
            }
        }

        if (reload) {
            this.selectorDiv.innerHTML = ''
            const titleDiv = this.getTitleDiv()
            this.selectorDiv.appendChild(titleDiv)
            const dirTable = this.getDirTable()
            this.selectorDiv.appendChild(dirTable)

            // If a file is selected, restore the highlighting.
            if (this.selectedTableIndex > -1 && this.selectedFileDir === this.displayedDirArray) {
                if (this.tableEntries[this.selectedTableIndex].classList.contains('text-highlight')) {
                    this.tableEntries[this.selectedTableIndex].classList.add('text-selected-and-highlight')
                } else {
                    this.tableEntries[this.selectedTableIndex].classList.add('text-selected')
                }
            } 
        }
    } // click

    getFullDirPath() {
        let dirPath = ''
        for (const dir of this.currDir) {
            dirPath += (dir + '/')
        }
        return dirPath
    }


} // class FileSelector