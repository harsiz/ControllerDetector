# ControllerDetector

Small terminal tool that finds controllers plugged into your PC (Xbox, PlayStation, generic gamepads) and prints the buttons you press.

Windows only for now. Xbox pads go through XInput, everything else through the old winmm joystick api, so no drivers or extra installs needed.

# Run

```
go build -o controllerdetector.exe .
controllerdetector.exe
```

Plug in a controller and press stuff, you get lines like `[xbox0] A down` and `[xbox0] A up`. Controllers that get plugged in or pulled out while it's running show up too.

Flags:

```
-list      just list controllers and quit
-axes      also print sticks and triggers
-dz 15     stick deadzone in percent
-step 10   how far an axis has to move before it prints
```

# Tests

```
go test ./...
```

# Notes

PS4 and PS5 pads get proper names (Cross, Circle, L1 and so on). Other non Xbox pads just show button numbers like B1, B2.

If you run DS4Windows or Steam Input your PS controller might show up as an Xbox pad instead, that's normal.
