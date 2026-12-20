# pixelstream

Stream videos to your [awtrix](https://github.com/Blueforcer/awtrix-ng/) clock with ease.

## Usage

pixelstream is a TUI (terminal user interface) application that can stream any video or movie to your awtrix clock and has built in media controls for pausing, playing, and seeking the video. As a bonus, you can also use it to view your clock's screen and change the current slide. [ffmpeg](https://ffmpeg.org) is required in order for video conversions to work.

In order to start the application, you'll need to call the `pixelstream` executable with the host (ip address and protocol) of your clock as the argument:

```bash
pixelstream --host http://192.168.1.170
```

YouTube video example:

```bash
yt-dlp -f b --get-url https://youtu.be/G1hKzCkywM8 | pixelstream -i -

```

This example uses yt-dlp to fetch a streamable url that gets passed into pixelstream. `-f b` tells yt-dlp to use the "best" single stream video that can be found; this is needed so it doesn't try to pass two streams into pixelstream (video+audio). `--get-url` tells yt-dlp not to download the video but just to output the stream url to standard output. `-i -` just tells pixelstream to fetch the input file from standard input.
