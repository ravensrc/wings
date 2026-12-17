# RavenSRC Wings

RavenSRC Wings runs game servers in Docker on Linux. It connects to [RavenSRC Panel](https://github.com/RavenSRC/panel) to manage installations, power actions, console output, resource usage, files, backups and SFTP.

## Running a node

1. Install Docker Engine on a Linux host. Create a node in the Panel under **Administration → Nodes**.
2. Save the node's generated configuration as `/etc/ravensrc/config.yml`. Restrict it to the Wings service account because it contains the node token. Keep existing storage paths when upgrading.
3. Configure HTTPS for public nodes and make the configured API and SFTP ports reachable. The defaults are 8080 and 2022.
4. Start Wings and check **Administration → Health** for a recent sample. Test a new server on an unused allocation before moving existing workloads.

To build from this checkout on Linux, use the Go version in [go.mod](go.mod).

```sh
CGO_ENABLED=0 go build -trimpath -o ./wings .
sudo ./wings --config /etc/ravensrc/config.yml
```

For a container deployment, review the [Compose example](docker-compose.example.yml) and adjust the image tag, ports, certificate mounts and storage directories first. The container controls Docker through the host socket. Use a trusted image and keep data paths identical inside and outside the container.

```sh
docker compose -f docker-compose.example.yml config --quiet
docker compose -f docker-compose.example.yml up -d
docker compose -f docker-compose.example.yml logs --tail=100 wings
```

## Contributing

We welcome code, tests and documentation. Read the [contribution guide](CONTRIBUTING.md), [build instructions](BUILDING.md) and [code of conduct](CODE_OF_CONDUCT.md). For vulnerabilities, follow [SECURITY.md](SECURITY.md).

## Reporting Issues

Submit Wings-specific issues and feature requests via [GitHub Issues](https://github.com/RavenSRC/Wings/issues/new).

## Attribution

RavenSRC Wings is derived from Pterodactyl Wings and distributed under the MIT License (see [LICENSE](LICENSE)).
It is an independent project and is not endorsed by or affiliated with the original project.
