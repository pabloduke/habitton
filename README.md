# habitton
Daemon tracking digital habits acorrs your LAN

## Habitton should run locally outside a docker container
## Mongo should be running on localhost:27017
## Docker compose is setup with mongo
## Running with Docker

To start the application with MongoDB:

```bash
docker-compose up -d
```

To view logs:

```bash
docker-compose logs -f
```

To stop the application:

```bash
docker-compose down
```
