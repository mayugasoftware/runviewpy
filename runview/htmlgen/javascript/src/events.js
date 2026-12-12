class Event {
    constructor(args) {
        this.eventType = args.eventType ?? (() => { throw new Error("eventType is required") })()
        this.index = args.index ?? (() => { throw new Error("index is required") })()
        // Location of the event in the code base.
        this.file = args.file ?? (() => { throw new Error("file is required") })()
        this.startPos = args.startPos ?? (() => { throw new Error("startPos is required") })()
        this.endPos = args.endPos ?? (() => { throw new Error("endPos is required") })()
        // Type and value of the data in the event.
        this.type = args.type ?? null
        this.value = args.value ?? null
        // Location string for display.
        this.locStr = args.locStr ?? ""
        // End index for call events that returned succesfully.
        this.endIndex = args.endIndex ?? null
    }
}
