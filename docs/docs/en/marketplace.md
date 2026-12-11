# Plugin Marketplace

[Documentation](index.md) · [Español](../marketplace.md)

Buzón bundles its plugin catalog and Lua files with the executable. You can browse and install bundled plugins without a network connection.

## Install a plugin

Run `buzon marketplace` or open **Marketplace** in the main menu. Choose a plugin and confirm its installation.

You can also use the command line:

```sh
buzon install plugin hello
```

For a Lua file you already have, pass its path to `buzon install plugin`. The command also accepts a URL to a Lua file. Review the source of plugins you install from external locations.

## Contribute a plugin

Add a Lua file under `plugins/`, register it in `plugins/registry.json`, and open a pull request. Use `require("buzon")` to load the [plugin API](Features/Plugins.md).
