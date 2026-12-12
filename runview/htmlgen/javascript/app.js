const appName = ''
document.title = appName

function getView() {
    const main = new MainView()
    main.load({ projectTree: projectTree, pythonCode: pythonCode, recordedEvents: recordedEvents,
         eventTypeCodes: eventTypeCodes, eventFileCodes: eventFileCodes })
    document.body.appendChild(main.viewPanel)
}
getView()
