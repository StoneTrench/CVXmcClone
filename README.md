# Minecraft Clone

This is a voxel game engine game thing. Uses the [CovarexEngine](github.com/StoneTrench/CovarexEngine).

Here's the [todo](./TODO.md) list.

If you want to contribute, refer to the [CONTRIBUTE.md](https://github.com/StoneTrench/CovarexEngine/blob/master/CONTRIBUTING.md) file in the engine repository.

## Build

To build this project run the following. This will create an `_out` folder, and build inside it.

```sh
$ sh s/build.sh
```

To run the project, avoid using `go run`, this will successfully run the program, but won't include the git version information, and will pollute the cloned repository with generated files. Instead use this:

```sh
$ sh s/run.sh
```

Or to build and run:

```sh
$ sh s/brun.sh
```

