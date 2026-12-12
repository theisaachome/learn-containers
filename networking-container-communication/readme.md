
# Networking Container Communication

## Build docker image file
```shell
docker build -t movie-app:dev .
```
## Run the container from docker images

```shell
docker run --name movie-app -p 3000:3000 -d --rm  movie-app:dev
```

## Setup mongoose db connection with docker 

```docker
docker run -d -p 27017:27017 --name mongoDb mongo
```

### Creating Container networks

- docker run --network my_network 

```shell
# when we want our containers to be connected to each other withing the same network
docker netowrk create mynetwork
docker run -p 3000:3000 -d --rm --name movie-app --network mynetwork movie-app:dev
docker run -p 3000:3000 -d --rm --name mongodb --network mynetwork mongodb
```