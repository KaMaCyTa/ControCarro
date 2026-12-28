# Документация по плагинам ControCarro

В ControCarro встроен собственный движок Lua 5.x — для работы плагинов не нужно ничего устанавливать и компилировать. Достаточно положить плагин в папку `plugins/` и перезапустить сервер.

## Структура папок

- `plugins/` — папка с плагинами:
  - **Папка-плагин**: `plugins/MyPlugin/` с файлами `plugin.yml`, `main.lua` и (по желанию) `config.yml` и дополнительными `.lua` модулями для `require(...)`.
  - **Один файл**: `plugins/MyPlugin.lua` (информация задаётся в таблице `PLUGIN = { name = "...", version = "1.0.0", author = "..." }`).
- `plugin_data/` — данные и конфиги плагинов. Для `plugins/MyPlugin/` создаётся папка `plugin_data/MyPlugin/`. Если внутри плагина есть `config.yml`, он копируется туда при первом запуске.

## Пример плагина

### `plugins/MyPlugin/plugin.yml`
```yaml
name: MyPlugin
version: 1.0.0
author: YourName
description: Пример плагина
main: main.lua
```

### `plugins/MyPlugin/config.yml`
```yaml
welcome_title: "§aПривет, {player}!"
reward_diamond: true
```

### `plugins/MyPlugin/main.lua`
```lua
local cfg = {}

function onEnable()
    cfg = plugin:getConfig()

    plugin:on("PlayerJoin", function(ev)
        local pl = ev.player
        local title = string.replace(cfg.welcome_title, "{player}", pl:name())
        pl:sendTitle(title, "§7Добро пожаловать на сервер", 10, 50, 10)
    end)

    plugin:registerCommand("kit", {
        aliases = { "k" },
        description = "Открыть меню наборов",
        playerOnly = true
    }, function(sender, args)
        local pl = sender:player()
        pl:openChestMenu({
            title = "§l§aНаборы",
            double = true,
            items = {
                [13] = { id = 264, count = 1, name = "§bАлмаз", lore = { "§7Нажми, чтобы забрать" } },
                [40] = { id = 152, count = 1, name = "§cЗакрыть" }
            },
            onClick = function(p, slot)
                if slot == 13 and cfg.reward_diamond then
                    p:giveItem(264, 0, 1)
                    p:sendMessage("§bВы получили алмаз!")
                    p:closeChestMenu()
                elseif slot == 40 then
                    p:closeChestMenu()
                end
            end
        })
    end)
end

function onDisable()
end
```

## Переопределение встроенных команд ядра

Любую стандартную команду ядра (`/ban`, `/kick`, `/tp`, `/gamemode`, `/help` и т.д.) можно заменить прямо из плагина, указав `override = true`:

```lua
plugin:registerCommand("ban", {
    override = true,
    permission = "mybans.ban",
    default = "op",
    description = "Своя система банов"
}, function(sender, args)
    if #args < 1 then
        sender:reply("§eИспользование: /ban <ник> [причина]")
        return
    end
    sender:reply("§cЗабанен через плагин: " .. args[1])
end)
```

Чтобы просто отключить встроенную команду без замены:
```lua
plugin:unregisterCommand("kick")
-- или:
server:unregisterCommand("kick")
```

## Глобальные объекты

### `plugin`
- Метаданные: `plugin:name()`, `plugin:version()`, `plugin:author()`, `plugin:description()`, `plugin:folder()`, `plugin:dataDir()`
- Логгер: `plugin:info(...)`, `plugin:warn(...)`, `plugin:error(...)`
- События: `local unsub = plugin:on(eventName, function(ev) ... end)`
- Команды:
  - `plugin:registerCommand(name, opts, function(sender, args) ... end)`
  - `plugin:registerCommand({ name = "...", override = true, aliases = {...}, description = "...", permission = "...", default = "everyone"|"op"|"none", playerOnly = false, consoleOnly = false }, fn)`
  - `plugin:unregisterCommand(name)`
- Планировщик (20 тиков = 1 сек): `local task = plugin:after(ticks, fn)`, `local task = plugin:every(ticks, fn)`, `task:cancel()`
- Конфиги и файлы (внутри `plugin_data/<Папка>/`):
  - `plugin:saveDefaultConfig([fileName])`
  - `plugin:getConfig([fileName], [defaults])`
  - `plugin:saveConfig([fileName], table)`
  - `plugin:readFile(relPath)`, `plugin:writeFile(relPath, content)`

### `server`
- `server:players()`, `server:player(name)`, `server:onlineCount()`, `server:maxPlayers()`
- `server:broadcast(msg)`, `server:dispatchCommand(cmd)`, `server:unregisterCommand(name)`, `server:version()`
- `server:world()`, `server:worlds()`, `server:loadWorld(name, generator, seed)`
- Голограммы: `server:spawnHologram(worldName, id, x, y, z, text)`, `server:updateHologram(id, text)`, `server:removeHologram(id)`
- NPC: `local npc = server:spawnNPC({ id, world, species, nameTag, x, y, z, yaw, pitch, scale, variant, immobile, lookAtPlayers, heldItem, heldItemMeta, onInteract })`, `server:npc(id)`, `server:npcs()`, `server:removeNPC(id)`
  - Методы `npc`: `id()`, `entityId()`, `world()`, `species()`, `nameTag()`, `setNameTag(text)`, `scale()`, `setScale(float)`, `variant()`, `setVariant(int)`, `pos()`, `teleport(x, y, z, yaw, pitch)`, `setLookAtPlayers(bool)`, `setHeldItem(id, meta)`, `onInteract(fn)`, `remove()`
- `server:plugins()`

### `world`
- `w:getBlock(x, y, z)`, `w:getMeta(x, y, z)`, `w:setBlock(x, y, z, id, meta)`, `w:highestBlock(x, z)`, `w:spawn()`
- `w:time()`, `w:setTime(ticks)`, `w:weather()`, `w:setWeather("clear"|"rain"|"thunder", ticks)`
- `w:gameRule(name)`, `w:setGameRule(name, bool)`
- `w:spawnMob(species, x, y, z, baby)`, `w:explode(x, y, z, radius, breakBlocks)`
- `w:playSound(name, x, y, z, vol, pitch)`, `w:spawnParticle(name, x, y, z, data)`, `w:dropItem(x, y, z, id, meta, count)`, `w:strikeLightning(x, y, z)`

### `player`
- Профиль: `pl:name()`, `pl:identity()`, `pl:ip()`, `pl:entityId()`, `pl:world()`, `pl:displayName()`, `pl:setDisplayName(name)`, `pl:nameTag()`, `pl:setNameTag(tag)`
- Характеристики: `pl:gamemode()`, `pl:setGamemode(0..3)`, `pl:pos()`, `pl:teleport(x, y, z)`, `pl:teleportWorld(world, x, y, z)`, `pl:health()`, `pl:setHealth(hp)`, `pl:maxHealth()`, `pl:setMaxHealth(hp)`, `pl:food()`, `pl:setFood(food)`, `pl:xpLevel()`, `pl:setXpLevel(lvl)`, `pl:addXp(amount)`
- Физика и вид: `pl:setMotion(vx, vy, vz)`, `pl:setAllowFlight(bool)`, `pl:setFlying(bool)`, `pl:isSneaking()`, `pl:isSprinting()`, `pl:isOnGround()`, `pl:scale()`, `pl:setScale(float)`, `pl:setImmobile(bool)`, `pl:setInvisible(bool)`, `pl:setFire(sec)`, `pl:extinguish()`
- Права: `pl:isOp()`, `pl:hasPermission(node)`, `pl:setPermission(node, bool)`, `pl:unsetPermission(node)`, `pl:clearPermissions()`
- Инвентарь и эффекты: `pl:heldItem()`, `pl:giveItem(id, dmg, count)`, `pl:giveNamedItem(id, dmg, count, name, lore)`, `pl:hasItem(id, dmg, count)`, `pl:countItem(id, dmg)`, `pl:removeItem(id, dmg, count)`, `pl:setArmor(0..3, id, dmg)`, `pl:clearInventory()`, `pl:applyEffect(id, amp, ticks)`, `pl:clearEffects()`
- Интерфейс и эффекты: `pl:playSound(name, vol, pitch)`, `pl:spawnParticle(name, x, y, z, data)`, `pl:sendMessage(text)`, `pl:sendPopup(text)`, `pl:sendTip(text)`, `pl:sendTitle(title, subtitle, fadeIn, stay, fadeOut)`, `pl:clearTitle()`, `pl:sendActionBar(text)`, `pl:showBossBar(id, title, health, color)`, `pl:hideBossBar(id)`
- Виртуальные сундуки: `pl:openChestMenu({ title, double, allowTake, items, onClick, onClose })`, `pl:closeChestMenu()`
- Прочее: `pl:transfer(host, port)`, `pl:kick(reason)`

### `sender`
- `sender:name()`, `sender:player()`, `sender:reply(text)`, `sender:isConsole()`, `sender:isOp()`, `sender:hasPermission(node)`

### Библиотеки Lua
Доступны `string`, `table`, `math`, безопасный `os` (`time`, `clock`, `date`), `json` (`encode`, `decode`) и `require("...")` внутри папки плагина. На один вызов действует лимит инструкций (`1 000 000`), чтобы бесконечный цикл в плагине не повесил сервер.

## Список событий (26)

Для отменяемых событий доступны `ev:cancel()`, `ev:setCancelled(bool)`, `ev:isCancelled()`.

| Событие | Отмена | Поля (`ev.*`) |
|---|---|---|
| `PlayerPreLogin` | да | `name`, `ip`, `kickMessage`, `ev:setKickMessage(msg)` |
| `PlayerJoin` | нет | `player` |
| `PlayerQuit` | нет | `player`, `reason` |
| `PlayerChat` | да | `player`, `message`, `ev:setMessage(msg)` |
| `PlayerMove` | да | `player`, `from` (`x,y,z`), `to` (`x,y,z`) |
| `PlayerInteract` | да | `player`, `block` (`x,y,z,id,meta`), `face`, `item` |
| `PlayerDamage` | да | `player`, `cause`, `amount`, `ev:setAmount(hp)` |
| `EntityDamageByEntity` | да | `attackerName`, `attackerEID`, `victimName`, `victimEID`, `amount`, `ev:setAmount(hp)` |
| `PlayerDeath` | нет | `player`, `message`, `ev:setMessage(msg)`, `keepInventory`, `ev:setKeepInventory(bool)` |
| `PlayerRespawn` | нет | `player`, `position`, `ev:setPosition(x,y,z)` |
| `PlayerDropItem` | да | `player`, `item` |
| `PlayerPickupItem` | да | `player`, `item` |
| `PlayerConsume` | да | `player`, `item` |
| `PlayerWorldChange` | да | `player`, `from`, `to` |
| `CommandPreprocess` | да | `player`, `command`, `ev:setCommand(cmd)` |
| `BlockBreak` | да | `player`, `block` (`x,y,z,id,meta`) |
| `BlockPlace` | да | `player`, `block` (`x,y,z,id,meta`) |
| `ContainerOpen` | да | `player`, `x, y, z`, `blockId` |
| `ContainerClose` | нет | `player`, `x, y, z`, `blockId` |
| `SignChange` | да | `player`, `x, y, z`, `lines`, `ev:setLine(1..4, text)` |
| `EntityExplode` | да | `x, y, z`, `radius`, `breakBlocks`, `ev:setBreakBlocks(bool)` |
| `WeatherChange` | да | `from`, `to` |
| `MobSpawn` | да | `species`, `x, y, z`, `baby` |
| `MobDeath` | нет | `entityId`, `species`, `x, y, z` |
| `ProjectileHit` | нет | `shooterEID`, `kind`, `x, y, z`, `hitEID` |
| `NPCInteract` | да | `player`, `npc` |

## Встроенные Go-плагины

Для написания плагина на Go реализуй интерфейс `api.Plugin` и зарегистрируй его в `init()` через `api.RegisterPlugin(&MyPlugin{})`.
