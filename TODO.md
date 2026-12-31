# TODO

- [ ] Chunk managing system
	- System to keep track of chunks. And to make sure they don't get edited by more than one system at a time.
	- [ ] Generate chunks
	- [ ] Save chunks
	- [ ] Load chunks
	- [ ] Track chunk changes

- [ ] Sublevels (ships)
	- [ ] Collision
		- [ ] Sublevel vs Level
		- [ ] Sublevel vs Sublevel
		- [ ] Sublevel vs Entity
	- [ ] Rigidbody physics
	- [ ] Rigidbody constraints (hinges etc)

- [ ] Level raycasts

- [ ] Fix mouse locking
	- [ ] When you hold left alt the mouse is unlocked (and used the same way to interact with the world), unless you're in a menu, where it is unlocked by default. Probably do it with a simple statemachine.

- [ ] Data driven settings menu
	- You can create settings declaration file, where you define your settings, their types and the menu item they show up as, with constraints and stuff (with JSON or something)
	- Keybinds are a special case.

- [ ] Keybinds
	- This should be implemented on the engine level, not the game level
	- [ ] Default value
	- [ ] Search by name, category, key, bound/unbound, conflicts
	- [ ] Show a keyboard visual, with conflicts in red and unused keys grayed out. If you over over it it shows the things bound to this one, and allows you to automatically search for them
