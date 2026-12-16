package cli

import "strings"

// Restrict operation flags to the commands that consume them. In particular
// never silently ignore a requested dry run, a mode, or a fetch policy.
func (o *options) validate() error {
	if o.has("help") {
		return nil
	}
	command := strings.Join(o.words, " ")
	if len(o.words) > 0 && o.words[0] == "connect" && len(o.words) == 2 {
		command = "connect"
	}
	if len(o.words) == 3 && (o.words[0] == "profiles" || o.words[0] == "subs") {
		command = strings.Join(o.words[:2], " ")
	}
	allowed := map[string]string{
		"service start": "user yes", "service stop": "user yes", "service restart": "user yes", "service enable": "user yes", "service disable": "user yes",
		"install": "user dry-run yes", "repair": "user dry-run yes", "uninstall": "user dry-run yes",
		"engines import": "engine file user dry-run yes", "engines remove": "engine user dry-run yes",
		"": "probe theme daemon auth-file", "exec": "", "config backup": "file encrypted yes", "config restore": "file yes", "config validate": "", "version": "", "doctor": "check-network probe", "engines verify": "engine file", "engines list": "",
		"profiles batch": "group probe", "profiles list": "search group tag sort favorites", "profiles show": "", "profiles import": "stdin file dry-run format group",
		"profiles add": "stdin file dry-run format group", "profiles clone": "name", "profiles tag": "name", "profiles group": "name",
		"profiles export": "file encrypted yes", "profiles edit": "file stdin format yes", "profiles favorite": "",
		"profiles rename": "name", "profiles delete": "yes", "profiles delete-all": "yes file", "profiles copy-address": "", "profiles copy-share": "yes", "profiles test": "probe auth-file",
		"subs rotate": "stdin direct via-proxy dry-run yes", "subs list": "", "subs add": "name stdin direct via-proxy allow-private yes interval timeout group format", "subs show": "", "subs refresh": "direct via-proxy dry-run", "subs watch": "direct via-proxy", "subs remove": "yes keep-profiles", "subs enable": "", "subs disable": "",
		"import": "stdin file clipboard dry-run format group", "ip": "refresh", "migrate": "file dry-run", "settings show": "", "settings set": "name value",
		"run": "profile mode probe dry-run auth-file", "routing show": "", "recover": "yes", "daemon run": "", "reconnect": "", "service status": "", "connect": "profile mode probe dry-run daemon auto-reconnect auth-file plan yes", "proxy env": "shell", "proxy gnome": "yes", "proxy gnome-restore": "yes", "status": "watch", "disconnect": "",
	}
	if command == "proxy gnome" || command == "proxy gnome-restore" {
		for flag := range o.flags {
			switch flag {
			case "yes", "json", "non-interactive", "ascii", "no-color", "data-dir":
			default:
				return invalid
			}
		}
	}
	if command == "connect" {
		managedTunnel := o.has("daemon") && o.flags["mode"] == "tunnel"
		if o.has("profile") == (len(o.words) == 2) || o.has("auto-reconnect") && (!o.has("daemon") || o.has("dry-run")) ||
			o.has("daemon") && (o.has("core") || o.has("dry-run") && !managedTunnel) ||
			(o.has("plan") || o.has("yes")) && (!managedTunnel || o.has("dry-run")) ||
			managedTunnel && (o.has("portable") || o.has("probe") || o.has("listen") || o.has("mixed-port") || o.has("socks-port") || o.has("http-port") || o.has("auth-file")) {
			return invalid
		}
	}
	if command == "recover" || strings.HasPrefix(command, "service ") && command != "service status" {
		if command == "recover" && o.has("user") || command != "recover" && !o.has("user") {
			return invalid
		}
		for flag := range o.flags {
			switch flag {
			case "user", "yes", "json", "non-interactive", "ascii", "no-color":
			default:
				return invalid
			}
		}
	}
	if command == "daemon run" && (o.has("passphrase-file") || o.has("listen") || o.has("mixed-port") || o.has("socks-port") || o.has("http-port")) {
		return invalid
	}
	local, ok := allowed[command]
	if !ok {
		return invalid
	}
	for flag := range o.flags {
		switch flag {
		case "json", "non-interactive", "no-color", "ascii", "core", "portable", "data-dir", "passphrase-file", "http-port", "socks-port", "listen", "mixed-port":
		default:
			if !strings.Contains(" "+local+" ", " "+flag+" ") {
				return invalid
			}
		}
	}
	if command == "doctor" && o.has("probe") != o.has("check-network") {
		return invalid
	}
	if o.has("theme") && o.flags["theme"] != "light" && o.flags["theme"] != "native" && o.flags["theme"] != "midnight" {
		return invalid
	}
	if command == "subs rotate" && (len(o.words) != 3 || !o.has("stdin") || o.has("yes") == o.has("dry-run") || o.has("direct") == o.has("via-proxy")) {
		return invalid
	}
	if command == "subs add" || command == "subs refresh" || command == "subs watch" {
		if o.has("direct") == o.has("via-proxy") || o.has("allow-private") && o.has("via-proxy") || o.has("yes") && !o.has("allow-private") {
			return invalid
		}
	}
	if (command == "connect" || command == "run") && o.has("mode") && o.flags["mode"] != "proxy" && o.flags["mode"] != "tunnel" {
		return invalid
	}
	return nil
}
