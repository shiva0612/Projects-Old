

```bash
~/Desktop/projects/url-shortner main* ❯ tree
.
├── Dockerfile
├── Readme.md
├── go.mod
├── go.sum
├── main.go
├── prom.go
├── readme_images
│   ├── dockerhub.png
│   ├── example.png
│   └── prometheus.png
└── top3.go

2 directories, 10 files```

```bash
docker build -t urlshort --target production .
docker run -d --name urlshort -p 8080:8080 -p 8081:8081 shiva0612/urlshort:latest 
```

```bash
~/Desktop/projects/url-shortner main* ❯ docker images                                  
REPOSITORY                  TAG          IMAGE ID       CREATED          SIZE
urlshort                    latest       6520d56735ac   3 minutes ago    23.1MB
```

![dockerhub](./readme_images/dockerhub.png)

```bash
~/Desktop/projects/url-shortner main* ❯ docker run -d --name urlshort -p 8080:8080 -p 8081:8081 shiva0612/urlshort:latest 

Unable to find image 'shiva0612/urlshort:latest' locally
latest: Pulling from shiva0612/urlshort
422ed46b1a92: Already exists 
32e6d868b10f: Already exists 
9e9ac8007e5b: Already exists 
f46b8105c550: Already exists 
Digest: sha256:81f1a2e62b6f8422af724e6ade3808ea5ff3f02b68bd7c3163f4f8d9d35650fc
Status: Downloaded newer image for shiva0612/urlshort:latest
f1b5c95dc08e7d5ede968919320f029811f36f66bccfcb08d386e91ed4959976

~/Desktop/projects/url-shortner main* 17s ❯ docker ps                                                                         
CONTAINER ID   IMAGE                       COMMAND                 CREATED          STATUS          PORTS                              NAMES
f1b5c95dc08e   shiva0612/urlshort:latest   "/bin/sh -c ./server"   11 seconds ago   Up 10 seconds   0.0.0.0:8080-8081->8080-8081/tcp   urlshort

```

![example](./readme_images/example.png)

![prometheus](./readme_images/prometheus.png)

