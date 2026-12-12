describe('Events Test', () =>  {

    it('New Event', () => {
        let newEvent = new Event({ eventType: 'def', index: 123, file: 'file.py', startPos: 29, endPos: 78 })
        expect(newEvent.type).toBe(null)
        expect(newEvent.value).toBe(null)
        expect(newEvent.endIndex).toBe(null)

        newEvent = new Event({ eventType: 'set', index: 9888, file: 'file2.py', startPos: 12, endPos: 118,
             type: 'int', value: '77', endIndex: 10004, locStr: "This is an event" })
        expect(newEvent.index).toBe(9888)
        expect(newEvent.file).toBe('file2.py')
        expect(newEvent.startPos).toBe(12)
        expect(newEvent.endPos).toBe(118)
        expect(newEvent.type).toBe('int')
        expect(newEvent.value).toBe('77')
        expect(newEvent.endIndex).toBe(10004)
        expect(newEvent.locStr).toBe("This is an event")
    })
})