# Minecraft Clone

The name is temporary.

## For next version

- [ ] Voxel models
- [ ] Raycast interaction
- [ ] Inventory
- [ ] Reorganize the project
	- [ ] Specifically, make the Game implementation cleaner
	- [ ] Clean up initialization order and runtime loop schedule (make it more deliberate)

# TODO

## Game

### World generator

| Name   | Description   |
|--------|---------------|
|Program | Collection of |

### Simulation manager

- [ ] Something something do ECS and shit

#### Multi-threaded simulation

- Dynamically create, split and combine threads, to simulate loaded parts of the game world.

#### Chunk manager

- [ ] Load chunks
- [ ] Unload chunks
- [ ] Save chunks
- [ ] Generate chunks

- [ ] Assign which chunks are visible to who

- [ ] Untangle ship chunks from static chunks?
	- [ ] Because ships

- [ ] Only receive and display chunks on the client
- [ ] Optional ability of client to generate chunks to reduce network traffic
	- [ ] In server configs, which leaks world generation configuration and seed

## Client

## Server
