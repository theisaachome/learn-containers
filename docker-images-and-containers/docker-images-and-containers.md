

## Using and Running Pre-Built Images

Example of running a pre-built image:
```shell
docker run node

```



## clean up docker images and containers
```shell
docker system prune -a
```


## list running containers
```shell
docker ps -a
```

## Interact with Running Containers
```shell
docker exec -it <container_id> /bin/bash

#Example
docker run -it node 
```

```shell
docker run -p 3000:80 docker-image-id 
```