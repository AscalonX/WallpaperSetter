# Wallpaper Setter

A simple Go program that sets a random wallpaper from a directory using [swww](https://github.com/LGFae/swww).

## Features

- Randomly selects a wallpaper from your image directory
- Smooth transitions with `swww`
- Environment variable configuration
- Works with Hyprland keybinds

## Prerequisites

- [swww](https://github.com/LGFae/swww) - wallpaper daemon
- Go 1.20 or higher

## Installation

```bash
git clone https://github.com/AscalonX/Wallpaper.git
cd Wallpaper
go mod download
go build -o wallpaper
```

## Setup

1. Create the config directory:
```bash
mkdir -p ~/.config/wallpaper
```

2. Copy the example environment file and update it:
```bash
cp .env.example ~/.config/wallpaper/.env
# OR just create it in the project directory
cp .env.example .env
```

3. Edit `.env` and set your wallpaper directory:
```
WALLPAPER_DIR=/path/to/your/wallpaper/images
```

## Usage

### Manual Run
```bash
./wallpaper
```

### Hyprland Keybind

Add to your `hyprland.conf`:
```
bind = SUPER, W, exec, /path/to/Wallpaper/wallpaper
```

## Configuration

Edit `.env` in your project directory:

```env
WALLPAPER_DIR=/home/user/Pictures/Wallpapers
```

## License

MIT
