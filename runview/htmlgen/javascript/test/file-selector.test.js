describe('File Selector Test', () =>  {

    it('General', () => {

        // Create an file selector div from arrays of filenames.
        const projectTree = ['root/directory', ['src', 'file1.py', 'file2.py'], ['no_events_dir', 'no_events_file.py'],
            ['test', 'test1.py', 'test2.py', 'test3.py', ['data', 'data1.txt']], 'setup.py']
        code = new Code( {projectTree: projectTree, pythonCode: {} } )
        code.containEvents = new Set(['src', 'src/file1.py', 'src/file2.py', 'test', 'test/test1.py', 'test/test3.py'])
        const fileSelector = new FileSelector({ code: code, clickCallback: clickCallBack.bind(this), changeCallback: changeCallback.bind(this),
            pathsToHighlight: new Set(['test', 'test/test2.py']) })
        callbackSource = null
        changeRecorded = false

        function clickCallBack(source) {
            // Capture the source of the callback in the tested FileSelector object.
            callBackSource = source
        }

        function changeCallback(source) {
            // Capture a call to turn off event view browser in the main app.
            changeRecorded = true
        }

        // Verify properties of top level display.

        expect(fileSelector.currDir).toEqual([]) // Root
        let selector = fileSelector.selectorDiv
        let titleDiv = selector.querySelector('#file-selector-title')
        expect(titleDiv.textContent).toBe('')
        let row0 = selector.querySelector('#row0')
        expect(row0.textContent).toBe('src')
        let row1 = selector.querySelector('#row1')
        expect(row1.textContent).toBe('no_events_dir')
        let row2 = selector.querySelector('#row2')
        expect(row2.textContent).toBe('test')
        let row3 = selector.querySelector('#row3')
        expect(row3.textContent).toBe('setup.py')
        
        // Directories and files that contain events should be indicated.
        expect(row0.classList).toContain('text-with-events')
        expect(row1.classList).not.toContain('text-with-events')
        expect(row2.classList).toContain('text-with-events')
        expect(row3.classList).not.toContain('text-with-events')

        // Verify highlighting.
        expect(row0.classList).not.toContain('text-highlight')
        expect(row1.classList).not.toContain('text-highlight')
        expect(row2.classList).toContain('text-highlight')
        expect(row3.classList).not.toContain('text-highlight')

        // Verify navigation between directories and file selection.

        // Simulate a click on 'test'.
        changeRecorded = false
        fileSelector.click(2)
        expect(changeRecorded).toBe(true)

        selector = fileSelector.selectorDiv
        titleDiv = selector.querySelector('#file-selector-title')
        expect(titleDiv.textContent).toBe('test/')
       
        row1 = selector.querySelector('#row1')
        expect(row1.textContent).toBe('test1.py')
        row2 = selector.querySelector('#row2')
        expect(row2.textContent).toBe('test2.py')
        row3 = selector.querySelector('#row3')
        expect(row3.textContent).toBe('test3.py')
        row4 = selector.querySelector('#row4')
        expect(row4.textContent).toBe('data')

        // Directories and files that contain events should be indicated.
        expect(row1.classList).toContain('text-with-events')
        expect(row2.classList).not.toContain('text-with-events')
        expect(row3.classList).toContain('text-with-events')
        expect(row4.classList).not.toContain('text-with-events')

        // Verify highlighting.
        expect(row1.classList).not.toContain('text-highlight')
        expect(row2.classList).toContain('text-highlight')
        expect(row3.classList).not.toContain('text-highlight')
        expect(row4.classList).not.toContain('text-highlight')

        // Verify navigating back to root when clicking on parent directory button.
        changeRecorded = false
        fileSelector.click(0)
        expect(changeRecorded).toBe(true)
        expect(fileSelector.currDir).toEqual([])

        // Navigate to test/data/, then click on the "home" button to get back to root.
        fileSelector.click(2)
        fileSelector.click(4)
        expect(fileSelector.currDir).toEqual(['test', 'data'])
        titleDiv = selector.querySelector('#file-selector-title')
        expect(titleDiv.textContent).toBe('test/data/')
        // Home
        fileSelector.click(-1)
        expect(fileSelector.currDir).toEqual([])
        titleDiv = selector.querySelector('#file-selector-title')
        expect(titleDiv.textContent).toBe('')

        // Click on src, then select file2.py.
        fileSelector.click(0)
        changeRecorded = false
        fileSelector.click(2)
        expect(changeRecorded).toBe(true)
        expect(callBackSource).toBe('src/file2.py')
        expect(fileSelector.selectedTableIndex).toBe(3)
        expect(fileSelector.tableEntries[3].classList).toContain('text-selected')

        // A second click on the displayed file turns it off.
        fileSelector.click(2)
        expect(callBackSource).toBe('')
        expect(fileSelector.selectedTableIndex).toBe(-1)
        expect(fileSelector.tableEntries[3].classList).not.toContain('text-selected')

        // Turn back on and step up to parent dir. Should see no highlighting.
        fileSelector.click(2)
        expect(fileSelector.tableEntries[3].classList).toContain('text-selected')
        fileSelector.click(0)
        expect(fileSelector.tableEntries[3].classList).not.toContain('text-selected')

        // Step back in. Highlighting should be restored.
        fileSelector.click(0)
        expect(fileSelector.tableEntries[3].classList).toContain('text-selected')

        // Step back to a different difectory and select another file.
        fileSelector.click(0)
        fileSelector.click(2)
        expect(fileSelector.tableEntries[3].classList).not.toContain('text-selected')
        fileSelector.click(2)
        expect(callBackSource).toBe('test/test2.py')
        expect(fileSelector.selectedTableIndex).toBe(3)
        expect(fileSelector.tableEntries[3].classList).toContain('text-selected-and-highlight')

        // Select a file in the home directory.
        fileSelector.click(-1)
        fileSelector.click(3)
        expect(callBackSource).toBe('setup.py')
        expect(fileSelector.selectedTableIndex).toBe(4)
        expect(fileSelector.tableEntries[4].classList).toContain('text-selected')
        // Unselect that file.
        fileSelector.click(3)
        expect(callBackSource).toBe('')
        expect(fileSelector.selectedTableIndex).toBe(-1)
        expect(fileSelector.tableEntries[3].classList).not.toContain('text-selected')

    }) // Directories and files

    it('Initialize with selected file', () => {
        // Pass a selected file into the constructor.
        // The file selector should start at the containing directory with the file marked as selected.

        const files = ['root/directory', ['src', 'file1.py', ['io', 'file2.py', 'file3.py']],
            ['test', 'test1.py'], 'info.py', 'setup.py']
        code = new Code( { projectTree: files, pythonCode: {} })
        let fileSelector = new FileSelector({ code: code, selectedFile: 'src/io/file2.py' })

        expect(fileSelector.currDir).toEqual(['src', 'io'])
        expect(fileSelector.parentDirs).toEqual([files, files[1]])
        titleDiv = fileSelector.selectorDiv.querySelector('#file-selector-title')
        expect(titleDiv.textContent).toBe('src/io/')
        expect(fileSelector.selectedTableIndex).toBe(2)
        expect(fileSelector.tableEntries[2].classList).toContain('text-selected')
        expect(fileSelector.tableEntries[0].classList).not.toContain('text-selected')
        expect(fileSelector.tableEntries[1].classList).not.toContain('text-selected')
        expect(fileSelector.tableEntries[3].classList).not.toContain('text-selected')

        // Selected file in the parent directory.
        fileSelector = new FileSelector({ code: code, selectedFile: 'setup.py' })

        expect(fileSelector.currDir).toEqual([])
        expect(fileSelector.parentDirs).toEqual([])
        titleDiv = fileSelector.selectorDiv.querySelector('#file-selector-title')
        expect(titleDiv.textContent).toBe('')
        expect(fileSelector.selectedTableIndex).toBe(4)
        expect(fileSelector.tableEntries[4].classList).toContain('text-selected')
        expect(fileSelector.tableEntries[0].classList).not.toContain('text-selected')
        expect(fileSelector.tableEntries[1].classList).not.toContain('text-selected')
        expect(fileSelector.tableEntries[2].classList).not.toContain('text-selected')
        expect(fileSelector.tableEntries[3].classList).not.toContain('text-selected')
    
    }) // Initialize with selected file

})
