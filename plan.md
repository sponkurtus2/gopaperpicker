# gopaperpicker

So, with this tool, you'll be able to setup a wallpaper dir, and then, with the cli tool,
you'll then choose a wallpaper from the ones you have in your configured dir.

# Tools

    -> Go
    -> Bubbles (For UI)
    -> feh (Or even more wallpaper tools)
    -> Kitty (Or a terminal that supports img view)

# Structure

    main.go -> This file will help to call the cli.
    config.go -> Here we will set settings like the wallpaper directory.
    cli.go -> File where the logic of the cli will go.
    ui.go -> ui things like the image displayer

# Functions

    [x] Function to set up a wallpaper dir
    [x] Install dependencies
    [x] Create required files
    [x] Detect if wallpaper dir is set, if not, then prompt the user to input it.
    
    [] Function to load images in a list
