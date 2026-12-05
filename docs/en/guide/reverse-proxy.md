# Reverse Proxy

Vial can be served behind a reverse proxy. The reverse proxy should be configured to proxy WebSocket connections in order for agents setup with a universal token to connect to the hub.

It's recommended to set the `APP_URL` environment variable because it's used for notification links and agent config generation.

```dotenv
APP_URL=https://beszel.example.com/base-path-if-applicable
```

## Caddy

```
vial.example.com {
	request_body {
		max_size 10MB
	}
	reverse_proxy 127.0.0.1:8090 {
		transport http {
			read_timeout 360s
		}
	}
}
```

### Serve at subpath with Caddy

```dotenv
APP_URL=https://beszel.example.com/base-path
```

```ini
vial.example.com {
	request_body {
		max_size 10MB
	}
	handle_path /base-path* {
		reverse_proxy 127.0.0.1:8090 {
			transport http {
				read_timeout 360s
			}
		}
	}
	respond 404
}
```

## Nginx

```nginx
server {
	listen 80;
	server_name vial.example.com;
	client_max_body_size 10M;

	location / {
		proxy_read_timeout 360s;
		proxy_http_version 1.1;
		proxy_set_header Upgrade $http_upgrade;
		proxy_set_header Connection "upgrade";

		proxy_set_header Host $host;
		proxy_set_header X-Real-IP $remote_addr;
		proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
		proxy_set_header X-Forwarded-Proto $scheme;

		proxy_pass http://127.0.0.1:8090;
	}
}
```

### Serve at subpath with Nginx

```dotenv
APP_URL=https://beszel.example.com/base-path
```

```nginx
server {
	listen 80;
	server_name vial.example.com;
	client_max_body_size 10M;

	location /base-path {
		proxy_read_timeout 360s;
		proxy_http_version 1.1;
		proxy_set_header Upgrade $http_upgrade;
		proxy_set_header Connection "upgrade";

		proxy_set_header Host $host;
		proxy_set_header X-Real-IP $remote_addr;
		proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
		proxy_set_header X-Forwarded-Proto $scheme;

		rewrite /base-path/(.*) /$1  break;

		proxy_pass http://127.0.0.1:8090;
	}
}
```

## Traefik

```yaml
vial:
  image: ghcr.io/mleczakm/vial:latest
  container_name: vial
  restart: unless-stopped
  volumes:
    - ./vial_data:/vial_data
    - ./vial_socket:/vial_socket
  networks:
    - traefik-network
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.vial.entrypoints=web,websecure"
    - "traefik.http.routers.vial.rule=Host(`vial.example.com`)"
    - "traefik.http.routers.vial.tls=true"
    - "traefik.http.routers.vial.tls.certresolver=your-cert-resolver"
    - "traefik.http.routers.vial.tls.domains[0].main=vial.example.com"
```

### Serve at subpath with Traefik

```dotenv
APP_URL=https://beszel.example.com/base-path
```

```yaml
vial:
  image: ghcr.io/mleczakm/vial:latest
  container_name: vial
  restart: unless-stopped
  volumes:
    - ./vial_data:/vial_data
    - ./vial_socket:/vial_socket
  networks:
    - traefik-network
  environment:
    - APP_URL=https://beszel.example.com/base-path
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.vial.entrypoints=web,websecure"
    - "traefik.http.routers.vial.rule=Host(`vial.example.com`) && PathPrefix(`/base-path`)"
    - "traefik.http.middlewares.strip-vial.stripprefix.prefixes=/base-path"
    - "traefik.http.routers.vial.middlewares=strip-vial@docker"
    - "traefik.http.routers.vial.tls=true"
    - "traefik.http.routers.vial.tls.certresolver=your-cert-resolver"
    - "traefik.http.routers.vial.tls.domains[0].main=vial.example.com"
```

## Apache

::: tip Enable Apache2 modules:

```bash
a2enmod proxy proxy_http proxy_wstunnel rewrite
```

:::

```apache
<VirtualHost *:443>
  ServerName vial.example.com

  ProxyPass / http://localhost:8090/
  ProxyPreserveHost on

  RewriteEngine on
  RewriteCond %{HTTP:Upgrade} websocket [NC]
  RewriteCond %{HTTP:Connection} upgrade [NC]
  RewriteRule ^/?(.*) "ws://localhost:8090/$1" [P,L]

</VirtualHost>
```

### Serve at subpath with Apache

```bash
APP_URL=https://beszel.example.com/base-path
```

```apache
<VirtualHost *:443>
  ServerName vial.example.com

  ProxyPass /base-path/ http://localhost:8090/
  ProxyPassReverse /base-path/ http://localhost:8090/
  ProxyPreserveHost on

  RewriteEngine on
  RewriteCond %{HTTP:Upgrade} websocket [NC]
  RewriteCond %{HTTP:Connection} upgrade [NC]
  RewriteRule ^/base-path/(.*) "ws://localhost:8090/$1" [P,L]

</VirtualHost>
```
