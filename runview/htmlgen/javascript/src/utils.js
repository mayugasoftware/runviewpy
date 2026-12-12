function getButtonImg(args) {
    // Get an image with clickable functionality.

    const name = args.name ?? (() => { throw new Error("name is required") })()
    const enabled = args.enabled ?? true

    const button = document.createElement('img')

    // Store information as custom properties for when the button gets enabled.
    button._title = args.title ?? name
    button._clickCallback = args.clickCallback ?? (() => { throw new Error("clickCallback is required") })()
    button._mouseEnter = buttonMouseEnter
    button._mouseLeave = buttonMouseLeave

    button.src = `images/${name}.png`
    button.classList.add('button-img')
    if (enabled) {
        enableButtonImg(button)
    } else {
        disableButtonImg(button)
    }
    
    function buttonMouseEnter() {
        button.classList.add('button-img-mouse-on')
    }

    function buttonMouseLeave() {
        button.classList.remove('button-img-mouse-on')
    }

    return button
}

function enableButtonImg(button) {

    button.classList.remove('button-img-disabled')

    // Hover tip
    button.title = button._title

    // Hover appearance
    button.addEventListener('mouseenter', button._mouseEnter)
    button.addEventListener('mouseleave', button._mouseLeave)

    // Click
    button.addEventListener('click', button._clickCallback)
}

function disableButtonImg(button) {
    button.classList.add('button-img-disabled')
    button.title = ''
    button.removeEventListener('mouseenter', button._mouseEnter)
    button.removeEventListener('mouseleave', button._mouseLeave)
    button.removeEventListener('click', button._clickCallback)
}
