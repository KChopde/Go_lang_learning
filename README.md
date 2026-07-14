# Go_lang_learning

To run .go files , I have created docker container and you can build and run using following commands.
eg.
docker build -t go-runner .

docker build -t go-runner filename.go

docker run --rm -it -v "${PWD}:/app" -w /app go-runner inputfromconsole.go
