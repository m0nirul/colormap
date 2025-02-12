# colormap

A simple Go utility to visualize and compare color palettes from hex codes.

## Features
- Input hex codes
- Generate palette preview
- Export visualization as PNG

## Installation

```sh
git clone https://github.com/yourusername/colormap.git
cd colormap
go build
```

## Usage

Execute with hex color codes as arguments:

```sh
./colormap #FF5733 #33FF57 #3357FF
```
This will display a preview window of the provided colors. You can export the visualization as a PNG by running:

```sh
./colormap --export=palette.png #FF5733 #33FF57 #3357FF
```

## Example

Sample command to preview and export a palette:

```sh
./colormap --export colors.png #1abc9c #2ecc71 #e74c3c #f39c12
```

The resulting `colors.png` file will contain a visualization of the given colors.

## License

MIT
