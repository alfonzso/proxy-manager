### Proxy-Manager

#### Aka small binary that manage proxy configuration in ubuntu/debian

Apps can be tweaked by this:

* apt       by /etc/apt/apt.conf.d/95proxies
* docker    by /etc/systemd/system/docker.service.d/00_http_proxy.conf
* git       with ```git config --global http.proxy <proxyUrl>```
* nix       by /run/systemd/system/nix-daemon.service.d/override.conf

