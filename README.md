# portkill

Instantly kill processes hogging your local development ports. Zero config, cross-platform CLI.

![portkill demo](demo.png)

## Why use this?
You know the pain: `Error: listen EADDRINUSE: address already in use :::3000`. 

Instead of Googling how to find the PID, opening Task Manager, or running `lsof` and `kill` manually, just run:

    portkill 3000

## Install
    go install github.com/kelly-leon/portkill@latest

## Usage
    portkill 3000           # Kills whatever is on port 3000
    portkill --list         # Lists active listening ports
    portkill --pid 1234     # Kills a specific PID
    portkill --name node    # Kills all processes named 'node'

## License
MIT