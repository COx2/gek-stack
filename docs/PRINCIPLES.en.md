# The thinking behind it

[日本語](PRINCIPLES.md) | English | [简体中文](PRINCIPLES.zh-CN.md)

There's just one thing GEK Stack hopes to do for you.

**Make it. Share it. Get it played.**

What you made doesn't stay on your own computer. It runs on someone else's screen, and they have fun with it. I chose these tools and habits to make that happy moment as easy to reach as possible. Here's why I picked each of them.

## Why these three

![Go, Ebitengine and Kompou side by side, all the same size](images/gek.en.svg)

### Go: write it, and build it for both systems

- From one computer, you can build for both Windows and the Mac.
- It builds without a C compiler, so all you need to set up is Go itself.
- You get a single executable file. There's no need to ask players to "install this other thing first".

### Ebitengine: draw it, hear it, run it

- The same code runs on both Windows and the Mac.
- It's a small idea, "update" and "draw" called 60 times a second, so there isn't much to learn before you can start.
- There's no special editor. Everything is code, so the text editor you already like will do.

### Kompou: turn it into installers people can open

- One definition makes the `.msi` for Windows and the `.pkg` and `.dmg` for the Mac.
- For the people who receive it, it's like any other app: install it, open it, and remove it when they're done.
- The definition of the installer is text as well, so it lives in Git right next to the code of your game.

## Two things I care about

### Code-made assets: the art and the sound are code, too

Can't draw? Can't write music? Please don't let that stop you. A circle, a triangle and a short beep are enough for a real game.

- To change a color or a shape, just try a different number.
- You can look back at what you changed in the Git history.
- You don't borrow any pictures or sounds, so there are no asset licenses to look up. (The [licenses](SHARING.en.md#pass-the-licenses-along-too) of the tools and libraries still apply.)

If you enjoy making pictures or sounds, please do use them. Go's `embed` puts the files inside your executable.

### One-command build: one command makes it all

When sharing takes a lot of steps, it slowly becomes a chore, doesn't it? So `scripts/build.sh` (`scripts\build.bat` on Windows) takes care of everything, from compiling to the installers.

- There are no steps to remember, so when you come back in half a year, you can build it again without getting lost.
- It becomes easy to say, "I fixed a little something, here's a new one!"

## It's fine to swap things out

You don't have to use all three. Take your time and find the shape that suits you.

- If you want 3D, try adding a library such as Tetra3D to Ebitengine.
- If you're only sharing with a few people nearby, sending the executable in a ZIP file is a perfectly good way, too. Just remember to put the [license texts](SHARING.en.md#pass-the-licenses-along-too) in with it.
- If you're making a desktop app that isn't a game, the building and sharing parts should still be useful.

If you get to "Make it. Share it. Get it played.", any combination is a great success.

## When another tool may suit you better

Every tool has things it's good at and things it isn't. In cases like these, you may have more fun with something else.

| You'd like to | Why |
| --- | --- |
| Have people play in a browser or on a phone | GEK Stack only covers the desktop |
| Place things with the mouse while you look at the screen | There's no editor here. I think Unity or Godot would suit you better |
| Make a big game with lots of pictures or 3D models | There's nothing here to help you manage assets |
| Have people play on Linux | It's planned next. I'd be grateful for your patience |
