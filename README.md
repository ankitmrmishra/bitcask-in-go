# bitcask-in-go

I wanted to learn go lang and then on twitter i stumbled upon Mrinal and arpit bhayani sir, Mrinal Inspired me to implement papers and leanr and now saw arpit sir's video on bitcask so I am implementing this and understading about go lang, db etc.
This might be a very poor implementaion and probably the worst you will ever see but the state of mind im in right now is very important for to me to attempt and prove myself that iam capable of something. Thank You

## Updates

### Current Update

- NOw adding the key value in the file along with their sizes and offsets to retriev it easliy
- Alos i will now recording video explaining whatever i have implemented and understood

### Previous Updates

- ~~Added the initial entry creation and file writing implementation.~~
- ~~ learned how to create file and ad data into it~~
- ~~creating decoding and encoding function~~
- ~~learned about offsets and how to create the header in the encoding function~~


## Requirements

- Go 1.23+

## Usage

Run the program:

```sh
go run .
```

Run tests:

```sh
go test -v ./...
```

Run static checks and formatting:

```sh
gofmt -l .
go vet ./...
```

Build a binary:

```sh
go build -o bin/demuxer.exe .
```
