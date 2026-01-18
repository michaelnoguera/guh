##  Guh

Made for William from a meme. The original source of the meme is unknown.

You can run it and it just does guh.

| Original Meme | Screenshot       |
|---------------|------------------|
| ![meme.png](meme.png) | ![screenshot.png](screenshot.png) |


### Build & Run from source
```
go mod tidy  # to get dependencies
go run .
```

### Bundle into a .app
```
go install fyne.io/tools/cmd/fyne@latest  # to install fyne tool
fyne package -os darwin -icon guh.png -release  # to make .app
```