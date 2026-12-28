//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package pluginloader

import (
	"fmt"
	"strings"

	ccapi "ControCarro/api"
	"ControCarro/script"
)

func wrapVec3(v ccapi.Vec3) script.Value {
	t := script.NewTable()
	t.SetStr("x", script.Num(float64(v.X)))
	t.SetStr("y", script.Num(float64(v.Y)))
	t.SetStr("z", script.Num(float64(v.Z)))
	return script.Tbl(t)
}

func wrapBlock(b ccapi.BlockSnapshot) script.Value {
	t := script.NewTable()
	t.SetStr("x", script.Int(int64(b.X)))
	t.SetStr("y", script.Int(int64(b.Y)))
	t.SetStr("z", script.Int(int64(b.Z)))
	t.SetStr("id", script.Int(int64(b.ID)))
	t.SetStr("meta", script.Int(int64(b.Meta)))
	return script.Tbl(t)
}

func wrapItem(it ccapi.ItemSnapshot) script.Value {
	t := script.NewTable()
	t.SetStr("id", script.Int(int64(it.ID)))
	t.SetStr("damage", script.Int(int64(it.Damage)))
	t.SetStr("meta", script.Int(int64(it.Damage)))
	t.SetStr("count", script.Int(int64(it.Count)))
	if it.Name != "" {
		t.SetStr("name", script.Str(it.Name))
	}
	return script.Tbl(t)
}

func wrapNPC(n ccapi.NPC, vm *script.VM, log ccapi.PluginLogger) script.Value {
	if n == nil {
		return script.Nil()
	}
	return script.User(&script.UserData{
		TypeName: "NPC",
		Raw:      n,
		Methods: map[string]script.GoFunc{
			"id": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Str(n.ID())}, nil
			},
			"entityId": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(n.EntityID())}, nil
			},
			"world": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Str(n.WorldName())}, nil
			},
			"species": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(n.Species()))}, nil
			},
			"nameTag": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Str(n.NameTag())}, nil
			},
			"setNameTag": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				n.SetNameTag(script.ArgStr(args, 1, ""))
				return nil, nil
			},
			"scale": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Num(float64(n.Scale()))}, nil
			},
			"setScale": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				n.SetScale(float32(script.ArgNum(args, 1, 1.0)))
				return nil, nil
			},
			"variant": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(n.Variant()))}, nil
			},
			"setVariant": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				n.SetVariant(int32(script.ArgInt(args, 1, 0)))
				return nil, nil
			},
			"pos": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{wrapVec3(n.Position())}, nil
			},
			"teleport": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				n.Teleport(
					float32(script.ArgNum(args, 1, 0)),
					float32(script.ArgNum(args, 2, 64)),
					float32(script.ArgNum(args, 3, 0)),
					float32(script.ArgNum(args, 4, 0)),
					float32(script.ArgNum(args, 5, 0)),
				)
				return nil, nil
			},
			"setLookAtPlayers": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				n.SetLookAtPlayers(script.ArgBool(args, 1, true))
				return nil, nil
			},
			"setHeldItem": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				n.SetHeldItem(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, 0)))
				return nil, nil
			},
			"onInteract": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				if len(args) < 2 {
					return nil, fmt.Errorf("npc:onInteract(callback) requires 1 argument")
				}
				cb := args[1]
				if cb.IsNil() {
					n.SetOnInteract(nil)
					return nil, nil
				}
				if cb.Kind != script.KindFunc && cb.Kind != script.KindGoFunc {
					return nil, fmt.Errorf("npc:onInteract: callback function expected")
				}
				n.SetOnInteract(func(pl ccapi.Player, npc ccapi.NPC) {
					if _, err := vm.Call(cb, wrapPlayer(pl, vm, log), wrapNPC(npc, vm, log)); err != nil {
						log.Error("NPC %s onInteract error: %v", npc.ID(), err)
					}
				})
				return nil, nil
			},
			"remove": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				n.Remove()
				return nil, nil
			},
		},
		ToString: func() string { return "NPC(" + n.ID() + ")" },
	})
}

func wrapPlayer(p ccapi.Player, vm *script.VM, log ccapi.PluginLogger) script.Value {
	if p == nil {
		return script.Nil()
	}
	methods := map[string]script.GoFunc{
		"name": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.Name())}, nil
		},
		"identity": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.Identity())}, nil
		},
		"ip": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.IP())}, nil
		},
		"entityId": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Int(p.EntityID())}, nil
		},
		"world": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.WorldName())}, nil
		},
		"worldName": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.WorldName())}, nil
		},
		"displayName": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.DisplayName())}, nil
		},
		"setDisplayName": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetDisplayName(script.ArgStr(args, 1, p.Name()))
			return nil, nil
		},
		"nameTag": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Str(p.NameTag())}, nil
		},
		"setNameTag": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetNameTag(script.ArgStr(args, 1, p.Name()))
			return nil, nil
		},
		"gamemode": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Int(int64(p.GameMode()))}, nil
		},
		"setGamemode": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetGameMode(int32(script.ArgInt(args, 1, 0)))
			return nil, nil
		},
		"pos": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{wrapVec3(p.Position())}, nil
		},
		"teleport": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.Teleport(float32(script.ArgNum(args, 1, 0)), float32(script.ArgNum(args, 2, 64)), float32(script.ArgNum(args, 3, 0)))
			return nil, nil
		},
		"teleportWorld": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			err := p.TeleportWorld(script.ArgStr(args, 1, "world"), float32(script.ArgNum(args, 2, 0)), float32(script.ArgNum(args, 3, 64)), float32(script.ArgNum(args, 4, 0)))
			if err != nil {
				return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
			}
			return []script.Value{script.Bool(true)}, nil
		},
		"health": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Num(float64(p.Health()))}, nil
		},
		"setHealth": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetHealth(float32(script.ArgNum(args, 1, 20)))
			return nil, nil
		},
		"maxHealth": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Num(float64(p.MaxHealth()))}, nil
		},
		"setMaxHealth": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetMaxHealth(float32(script.ArgNum(args, 1, 20)))
			return nil, nil
		},
		"food": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Num(float64(p.Food()))}, nil
		},
		"setFood": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetFood(float32(script.ArgNum(args, 1, 20)))
			return nil, nil
		},
		"xpLevel": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Int(int64(p.XPLevel()))}, nil
		},
		"setXpLevel": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetXPLevel(int32(script.ArgInt(args, 1, 0)))
			return nil, nil
		},
		"addXp": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.AddXP(int32(script.ArgInt(args, 1, 0)))
			return nil, nil
		},
		"isOp": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(p.IsOperator())}, nil
		},
		"hasPermission": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(p.HasPermission(script.ArgStr(args, 1, "")))}, nil
		},
		"setPermission": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetPermission(script.ArgStr(args, 1, ""), script.ArgBool(args, 2, true))
			return nil, nil
		},
		"unsetPermission": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.UnsetPermission(script.ArgStr(args, 1, ""))
			return nil, nil
		},
		"clearPermissions": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			p.ClearPermissions()
			return nil, nil
		},
		"playSound": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.PlaySound(script.ArgStr(args, 1, ""), float32(script.ArgNum(args, 2, 1)), float32(script.ArgNum(args, 3, 1)))
			return nil, nil
		},
		"spawnParticle": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SpawnParticle(
				script.ArgStr(args, 1, "heart"),
				float32(script.ArgNum(args, 2, 0)),
				float32(script.ArgNum(args, 3, 64)),
				float32(script.ArgNum(args, 4, 0)),
				int32(script.ArgInt(args, 5, 0)),
			)
			return nil, nil
		},
		"sendMessage": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SendMessage(script.ArgStr(args, 1, ""))
			return nil, nil
		},
		"sendPopup": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SendPopup(script.ArgStr(args, 1, ""))
			return nil, nil
		},
		"sendTip": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SendTip(script.ArgStr(args, 1, ""))
			return nil, nil
		},
		"sendTitle": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SendTitle(
				script.ArgStr(args, 1, ""),
				script.ArgStr(args, 2, ""),
				int32(script.ArgInt(args, 3, 10)),
				int32(script.ArgInt(args, 4, 40)),
				int32(script.ArgInt(args, 5, 10)),
			)
			return nil, nil
		},
		"clearTitle": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			p.ClearTitle()
			return nil, nil
		},
		"sendActionBar": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SendActionBar(script.ArgStr(args, 1, ""))
			return nil, nil
		},
		"showBossBar": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.ShowBossBar(
				script.ArgStr(args, 1, "default"),
				script.ArgStr(args, 2, ""),
				float32(script.ArgNum(args, 3, 1.0)),
				uint32(script.ArgInt(args, 4, 0)),
			)
			return nil, nil
		},
		"hideBossBar": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.HideBossBar(script.ArgStr(args, 1, "default"))
			return nil, nil
		},
		"transfer": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.Transfer(script.ArgStr(args, 1, ""), uint16(script.ArgInt(args, 2, 19132)))
			return nil, nil
		},
		"kick": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.Kick(script.ArgStr(args, 1, ""))
			return nil, nil
		},
		"heldItem": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{wrapItem(p.HeldItem())}, nil
		},
		"giveItem": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			ok := p.GiveItem(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, 0)), int32(script.ArgInt(args, 3, 1)))
			return []script.Value{script.Bool(ok)}, nil
		},
		"giveNamedItem": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			var lore []string
			if len(args) >= 6 && args[5].Kind == script.KindTable && args[5].T != nil {
				for i := 1; i <= args[5].T.Len(); i++ {
					lore = append(lore, args[5].T.GetInt(i).String())
				}
			}
			ok := p.GiveNamedItem(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, 0)), int32(script.ArgInt(args, 3, 1)), script.ArgStr(args, 4, ""), lore)
			return []script.Value{script.Bool(ok)}, nil
		},
		"hasItem": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(p.HasItem(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, -1)), int32(script.ArgInt(args, 3, 1))))}, nil
		},
		"countItem": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			return []script.Value{script.Int(int64(p.CountItem(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, -1)))))}, nil
		},
		"removeItem": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(p.RemoveItem(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, -1)), int32(script.ArgInt(args, 3, 1))))}, nil
		},
		"setArmor": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetArmor(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, 0)), int32(script.ArgInt(args, 3, 0)))
			return nil, nil
		},
		"clearInventory": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			p.ClearInventory()
			return nil, nil
		},
		"applyEffect": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.ApplyEffect(int32(script.ArgInt(args, 1, 1)), int32(script.ArgInt(args, 2, 0)), int32(script.ArgInt(args, 3, 200)))
			return nil, nil
		},
		"clearEffects": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			p.ClearEffects()
			return nil, nil
		},
		"setMotion": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetMotion(float32(script.ArgNum(args, 1, 0)), float32(script.ArgNum(args, 2, 0)), float32(script.ArgNum(args, 3, 0)))
			return nil, nil
		},
		"setAllowFlight": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetAllowFlight(script.ArgBool(args, 1, true))
			return nil, nil
		},
		"setFlying": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetFlying(script.ArgBool(args, 1, true))
			return nil, nil
		},
		"isSneaking": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(p.IsSneaking())}, nil
		},
		"isSprinting": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(p.IsSprinting())}, nil
		},
		"isOnGround": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(p.IsOnGround())}, nil
		},
		"scale": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Num(float64(p.Scale()))}, nil
		},
		"setScale": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetScale(float32(script.ArgNum(args, 1, 1.0)))
			return nil, nil
		},
		"setImmobile": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetImmobile(script.ArgBool(args, 1, true))
			return nil, nil
		},
		"setInvisible": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetInvisible(script.ArgBool(args, 1, true))
			return nil, nil
		},
		"setFire": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			p.SetFire(int32(script.ArgInt(args, 1, 5)))
			return nil, nil
		},
		"extinguish": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			p.Extinguish()
			return nil, nil
		},
		"openChestMenu": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			if len(args) < 2 || args[1].Kind != script.KindTable {
				return nil, fmt.Errorf("openChestMenu: menu table expected")
			}
			tbl := args[1].T
			menu := ccapi.ChestMenu{
				Title:  tbl.GetStr("title").String(),
				Double: tbl.GetStr("double").Truthy(),
				Items:  make(map[int32]ccapi.ItemSnapshot),
			}
			if at := tbl.GetStr("allowTake"); !at.IsNil() {
				v := at.Truthy()
				menu.AllowTake = &v
			}
			if tbl.GetStr("title").IsNil() {
				menu.Title = "Menu"
			}
			if itemsVal := tbl.GetStr("items"); itemsVal.Kind == script.KindTable && itemsVal.T != nil {
				for _, k := range itemsVal.T.Keys() {
					slot, ok := k.AsInt()
					if !ok || slot < 0 || slot >= 54 {
						continue
					}
					iv := itemsVal.T.Get(k)
					if iv.Kind == script.KindTable && iv.T != nil {
						id, _ := iv.T.GetStr("id").AsInt()
						dmg, _ := iv.T.GetStr("damage").AsInt()
						if iv.T.GetStr("damage").IsNil() && !iv.T.GetStr("meta").IsNil() {
							dmg, _ = iv.T.GetStr("meta").AsInt()
						}
						cnt, okCnt := iv.T.GetStr("count").AsInt()
						if !okCnt || cnt <= 0 {
							cnt = 1
						}
						var customName string
						if nv := iv.T.GetStr("name"); !nv.IsNil() {
							customName = nv.String()
						}
						var lore []string
						if lv := iv.T.GetStr("lore"); lv.Kind == script.KindTable && lv.T != nil {
							for i := 1; i <= lv.T.Len(); i++ {
								lore = append(lore, lv.T.GetInt(i).String())
							}
						}
						menu.Items[int32(slot)] = ccapi.ItemSnapshot{
							ID:     int32(id),
							Damage: int32(dmg),
							Count:  int32(cnt),
							Name:   customName,
							Lore:   lore,
						}
					} else if id, ok := iv.AsInt(); ok && id > 0 {
						menu.Items[int32(slot)] = ccapi.ItemSnapshot{ID: int32(id), Count: 1}
					}
				}
			}
			onClickFn := tbl.GetStr("onClick")
			if onClickFn.Kind == script.KindFunc || onClickFn.Kind == script.KindGoFunc {
				menu.OnClick = func(pl ccapi.Player, slot int32, clicked ccapi.ItemSnapshot) {
					if _, err := vm.Call(onClickFn, wrapPlayer(pl, vm, log), script.Int(int64(slot)), wrapItem(clicked)); err != nil {
						log.Error("ChestMenu onClick error: %v", err)
					}
				}
			}
			onCloseFn := tbl.GetStr("onClose")
			if onCloseFn.Kind == script.KindFunc || onCloseFn.Kind == script.KindGoFunc {
				menu.OnClose = func(pl ccapi.Player) {
					if _, err := vm.Call(onCloseFn, wrapPlayer(pl, vm, log)); err != nil {
						log.Error("ChestMenu onClose error: %v", err)
					}
				}
			}
			p.OpenChestMenu(menu)
			return nil, nil
		},
		"closeChestMenu": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			p.CloseChestMenu()
			return nil, nil
		},
		"closeMenu": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			p.CloseChestMenu()
			return nil, nil
		},
	}
	return script.User(&script.UserData{
		TypeName: "Player",
		Raw:      p,
		Methods:  methods,
		ToString: func() string { return "Player(" + p.Name() + ")" },
	})
}

func wrapWorld(w ccapi.World) script.Value {
	if w == nil {
		return script.Nil()
	}
	return script.User(&script.UserData{
		TypeName: "World",
		Raw:      w,
		Methods: map[string]script.GoFunc{
			"getBlock": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(w.GetBlock(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, 0)), int32(script.ArgInt(args, 3, 0)))))}, nil
			},
			"getMeta": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(w.GetMeta(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, 0)), int32(script.ArgInt(args, 3, 0)))))}, nil
			},
			"setBlock": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				w.SetBlock(
					int32(script.ArgInt(args, 1, 0)),
					int32(script.ArgInt(args, 2, 0)),
					int32(script.ArgInt(args, 3, 0)),
					int32(script.ArgInt(args, 4, 0)),
					int32(script.ArgInt(args, 5, 0)),
				)
				return nil, nil
			},
			"highestBlock": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(w.HighestBlock(int32(script.ArgInt(args, 1, 0)), int32(script.ArgInt(args, 2, 0)))))}, nil
			},
			"spawn": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				sp := w.Spawn()
				t := script.NewTable()
				t.Set(script.Str("x"), script.Num(float64(sp.X)))
				t.Set(script.Str("y"), script.Num(float64(sp.Y)))
				t.Set(script.Str("z"), script.Num(float64(sp.Z)))
				return []script.Value{script.Tbl(t)}, nil
			},
			"time": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(w.Time()))}, nil
			},
			"setTime": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				w.SetTime(int32(script.ArgInt(args, 1, 0)))
				return nil, nil
			},
			"weather": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Str(w.Weather())}, nil
			},
			"setWeather": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				ok := w.SetWeather(script.ArgStr(args, 1, "clear"), int32(script.ArgInt(args, 2, 0)))
				return []script.Value{script.Bool(ok)}, nil
			},
			"gameRule": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				v, ok := w.GameRule(script.ArgStr(args, 1, ""))
				if !ok {
					return []script.Value{script.Nil()}, nil
				}
				return []script.Value{script.Bool(v)}, nil
			},
			"setGameRule": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				ok := w.SetGameRule(script.ArgStr(args, 1, ""), script.ArgBool(args, 2, true))
				return []script.Value{script.Bool(ok)}, nil
			},
			"spawnMob": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				id, ok := w.SpawnMob(
					script.ArgStr(args, 1, "pig"),
					float32(script.ArgNum(args, 2, 0)),
					float32(script.ArgNum(args, 3, 64)),
					float32(script.ArgNum(args, 4, 0)),
					script.ArgBool(args, 5, false),
				)
				if !ok {
					return []script.Value{script.Nil()}, nil
				}
				return []script.Value{script.Int(int64(id))}, nil
			},
			"explode": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				w.Explode(
					float32(script.ArgNum(args, 1, 0)),
					float32(script.ArgNum(args, 2, 64)),
					float32(script.ArgNum(args, 3, 0)),
					float32(script.ArgNum(args, 4, 4)),
					script.ArgBool(args, 5, true),
				)
				return nil, nil
			},
			"playSound": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				w.PlaySound(
					script.ArgStr(args, 1, ""),
					float32(script.ArgNum(args, 2, 0)),
					float32(script.ArgNum(args, 3, 64)),
					float32(script.ArgNum(args, 4, 0)),
					float32(script.ArgNum(args, 5, 1)),
					float32(script.ArgNum(args, 6, 1)),
				)
				return nil, nil
			},
			"spawnParticle": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				w.SpawnParticle(
					script.ArgStr(args, 1, "heart"),
					float32(script.ArgNum(args, 2, 0)),
					float32(script.ArgNum(args, 3, 64)),
					float32(script.ArgNum(args, 4, 0)),
					int32(script.ArgInt(args, 5, 0)),
				)
				return nil, nil
			},
			"dropItem": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				w.DropItem(
					float32(script.ArgNum(args, 1, 0)),
					float32(script.ArgNum(args, 2, 64)),
					float32(script.ArgNum(args, 3, 0)),
					int32(script.ArgInt(args, 4, 0)),
					int32(script.ArgInt(args, 5, 0)),
					int32(script.ArgInt(args, 6, 1)),
				)
				return nil, nil
			},
			"strikeLightning": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				w.StrikeLightning(
					float32(script.ArgNum(args, 1, 0)),
					float32(script.ArgNum(args, 2, 64)),
					float32(script.ArgNum(args, 3, 0)),
				)
				return nil, nil
			},
		},
	})
}

func wrapServer(s ccapi.Server, cmds *ccapi.CommandRegistry, ctx *ccapi.PluginContext, vm *script.VM, log ccapi.PluginLogger) script.Value {
	if s == nil {
		return script.Nil()
	}
	return script.User(&script.UserData{
		TypeName: "Server",
		Raw:      s,
		Methods: map[string]script.GoFunc{
			"players": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				t := script.NewTable()
				for i, p := range s.Players() {
					t.SetInt(i+1, wrapPlayer(p, vm, log))
				}
				return []script.Value{script.Tbl(t)}, nil
			},
			"player": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{wrapPlayer(s.PlayerByName(script.ArgStr(args, 1, "")), vm, log)}, nil
			},
			"onlineCount": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(s.OnlineCount()))}, nil
			},
			"maxPlayers": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Int(int64(s.MaxPlayers()))}, nil
			},
			"broadcast": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				s.BroadcastMessage(script.ArgStr(args, 1, ""))
				return nil, nil
			},
			"dispatchCommand": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				s.DispatchCommand(script.ArgStr(args, 1, ""))
				return nil, nil
			},
			"unregisterCommand": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				if cmds == nil {
					return []script.Value{script.Bool(false)}, nil
				}
				name := strings.TrimSpace(script.ArgStr(args, 1, ""))
				if name == "" {
					return []script.Value{script.Bool(false)}, nil
				}
				if cmds.Has(name) {
					cmds.Unregister(name)
					return []script.Value{script.Bool(true)}, nil
				}
				if cmds.IsReserved(name) {
					cmds.DisableBuiltin(name)
					if ctx != nil {
						ctx.Track(func() { cmds.RestoreBuiltin(name) })
					}
					return []script.Value{script.Bool(true)}, nil
				}
				return []script.Value{script.Bool(false)}, nil
			},
			"version": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Str(s.Version())}, nil
			},
			"world": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{wrapWorld(s.World())}, nil
			},
			"worlds": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.FromGo(s.Worlds())}, nil
			},
			"loadWorld": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				err := s.LoadWorld(script.ArgStr(args, 1, ""), script.ArgStr(args, 2, "normal"), script.ArgInt(args, 3, 0))
				if err != nil {
					return []script.Value{script.Bool(false), script.Str(err.Error())}, nil
				}
				return []script.Value{script.Bool(true)}, nil
			},
			"spawnHologram": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				s.SpawnHologram(
					script.ArgStr(args, 1, "world"),
					script.ArgStr(args, 2, ""),
					float32(script.ArgNum(args, 3, 0)),
					float32(script.ArgNum(args, 4, 65)),
					float32(script.ArgNum(args, 5, 0)),
					script.ArgStr(args, 6, ""),
				)
				return nil, nil
			},
			"updateHologram": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{script.Bool(s.UpdateHologram(script.ArgStr(args, 1, ""), script.ArgStr(args, 2, "")))}, nil
			},
			"removeHologram": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{script.Bool(s.RemoveHologram(script.ArgStr(args, 1, "")))}, nil
			},
			"spawnNPC": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				if len(args) < 2 || args[1].Kind != script.KindTable || args[1].T == nil {
					return nil, fmt.Errorf("server:spawnNPC(opts) expects a table")
				}
				t := args[1].T
				spec := ccapi.NPCSpec{
					ID:            t.GetStr("id").String(),
					WorldName:     t.GetStr("world").String(),
					Species:       t.GetStr("species").String(),
					NameTag:       t.GetStr("nameTag").String(),
					Immobile:      true,
					LookAtPlayers: true,
					Scale:         1.0,
				}
				if t.GetStr("id").IsNil() {
					spec.ID = ""
				}
				if t.GetStr("world").IsNil() {
					spec.WorldName = ""
				}
				if t.GetStr("species").IsNil() {
					spec.Species = "villager"
				}
				if t.GetStr("nameTag").IsNil() {
					if !t.GetStr("name").IsNil() {
						spec.NameTag = t.GetStr("name").String()
					} else {
						spec.NameTag = ""
					}
				}
				if v, ok := t.GetStr("x").AsNumber(); ok {
					spec.X = float32(v)
				}
				if v, ok := t.GetStr("y").AsNumber(); ok {
					spec.Y = float32(v)
				}
				if v, ok := t.GetStr("z").AsNumber(); ok {
					spec.Z = float32(v)
				}
				if v, ok := t.GetStr("yaw").AsNumber(); ok {
					spec.Yaw = float32(v)
				}
				if v, ok := t.GetStr("pitch").AsNumber(); ok {
					spec.Pitch = float32(v)
				}
				if v, ok := t.GetStr("scale").AsNumber(); ok && v > 0 {
					spec.Scale = float32(v)
				}
				if v, ok := t.GetStr("variant").AsInt(); ok {
					spec.Variant = int32(v)
				}
				if v := t.GetStr("immobile"); !v.IsNil() {
					spec.Immobile = v.Truthy()
				}
				if v := t.GetStr("lookAtPlayers"); !v.IsNil() {
					spec.LookAtPlayers = v.Truthy()
				}
				if v, ok := t.GetStr("heldItem").AsInt(); ok {
					spec.HeldItemID = int32(v)
				}
				if v, ok := t.GetStr("heldItemMeta").AsInt(); ok {
					spec.HeldItemMeta = int32(v)
				}
				cb := t.GetStr("onInteract")
				if cb.Kind == script.KindFunc || cb.Kind == script.KindGoFunc {
					spec.OnInteract = func(pl ccapi.Player, npc ccapi.NPC) {
						if _, err := vm.Call(cb, wrapPlayer(pl, vm, log), wrapNPC(npc, vm, log)); err != nil {
							log.Error("NPC %s onInteract error: %v", npc.ID(), err)
						}
					}
				}
				npc, err := s.SpawnNPC(spec)
				if err != nil {
					return []script.Value{script.Nil(), script.Str(err.Error())}, nil
				}
				return []script.Value{wrapNPC(npc, vm, log)}, nil
			},
			"npc": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				npc, ok := s.NPC(script.ArgStr(args, 1, ""))
				if !ok {
					return []script.Value{script.Nil()}, nil
				}
				return []script.Value{wrapNPC(npc, vm, log)}, nil
			},
			"npcs": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				tbl := script.NewTable()
				for i, n := range s.NPCs() {
					tbl.SetInt(i+1, wrapNPC(n, vm, log))
				}
				return []script.Value{script.Tbl(tbl)}, nil
			},
			"removeNPC": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{script.Bool(s.RemoveNPC(script.ArgStr(args, 1, "")))}, nil
			},
			"plugins": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				t := script.NewTable()
				for i, st := range s.Plugins() {
					row := script.NewTable()
					row.SetStr("name", script.Str(st.Name))
					row.SetStr("version", script.Str(st.Version))
					row.SetStr("author", script.Str(st.Author))
					row.SetStr("description", script.Str(st.Description))
					row.SetStr("enabled", script.Bool(st.Enabled))
					t.SetInt(i+1, script.Tbl(row))
				}
				return []script.Value{script.Tbl(t)}, nil
			},
		},
	})
}

func wrapCommandSender(cc ccapi.CommandContext, vm *script.VM, log ccapi.PluginLogger) script.Value {
	return script.User(&script.UserData{
		TypeName: "CommandSender",
		Raw:      cc,
		Methods: map[string]script.GoFunc{
			"name": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Str(cc.SenderName())}, nil
			},
			"isConsole": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Bool(cc.IsConsole())}, nil
			},
			"isPlayer": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Bool(!cc.IsConsole() && cc.Player() != nil)}, nil
			},
			"isOp": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{script.Bool(cc.IsOperator())}, nil
			},
			"hasPermission": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				return []script.Value{script.Bool(cc.HasPermission(script.ArgStr(args, 1, "")))}, nil
			},
			"reply": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				cc.Reply(script.ArgStr(args, 1, ""))
				return nil, nil
			},
			"sendMessage": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				cc.Reply(script.ArgStr(args, 1, ""))
				return nil, nil
			},
			"player": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
				return []script.Value{wrapPlayer(cc.Player(), vm, log)}, nil
			},
		},
	})
}

func cancellableMethods(cancel func(), setCancelled func(bool), isCancelled func() bool) map[string]script.GoFunc {
	return map[string]script.GoFunc{
		"cancel": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			cancel()
			return nil, nil
		},
		"setCancelled": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
			setCancelled(script.ArgBool(args, 1, true))
			return nil, nil
		},
		"isCancelled": func(_ *script.VM, _ []script.Value) ([]script.Value, error) {
			return []script.Value{script.Bool(isCancelled())}, nil
		},
	}
}

func makeEventObj(name string, fields map[string]script.Value, methods map[string]script.GoFunc) script.Value {
	return script.User(&script.UserData{
		TypeName: name,
		Methods:  methods,
		GetField: func(k string) (script.Value, bool) {
			v, ok := fields[k]
			return v, ok
		},
	})
}

func bindEvent(ctx *ccapi.PluginContext, vm *script.VM, eventName string, fn script.Value) (func(), error) {
	if ctx == nil || ctx.Events == nil {
		return nil, fmt.Errorf("event bus unavailable")
	}
	if fn.Kind != script.KindFunc && fn.Kind != script.KindGoFunc {
		return nil, fmt.Errorf("plugin:on(%q): callback function expected", eventName)
	}
	invoke := func(evObj script.Value) {
		if _, err := vm.Call(fn, evObj); err != nil {
			ctx.Logger.Error("Event %s error: %v", eventName, err)
		}
	}
	switch strings.ToLower(strings.TrimSpace(eventName)) {
	case "playerprelogin", "prelogin":
		return ctx.Events.PlayerPreLogin(func(ev *ccapi.PlayerPreLoginEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			m["setKickMessage"] = func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				ev.SetKickMessage(script.ArgStr(args, 1, ""))
				return nil, nil
			}
			invoke(makeEventObj("PlayerPreLoginEvent", map[string]script.Value{
				"name": script.Str(ev.Name), "ip": script.Str(ev.IP), "kickMessage": script.Str(ev.KickMessage),
			}, m))
		}), nil
	case "playerjoin", "join":
		return ctx.Events.PlayerJoin(func(ev *ccapi.PlayerJoinEvent) {
			invoke(makeEventObj("PlayerJoinEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger),
			}, nil))
		}), nil
	case "playerquit", "quit":
		return ctx.Events.PlayerQuit(func(ev *ccapi.PlayerQuitEvent) {
			invoke(makeEventObj("PlayerQuitEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "reason": script.Str(ev.Reason),
			}, nil))
		}), nil
	case "playerchat", "chat":
		return ctx.Events.PlayerChat(func(ev *ccapi.PlayerChatEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			m["setMessage"] = func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				ev.SetMessage(script.ArgStr(args, 1, ""))
				return nil, nil
			}
			invoke(makeEventObj("PlayerChatEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "message": script.Str(ev.Message),
			}, m))
		}), nil
	case "playermove", "move":
		return ctx.Events.PlayerMove(func(ev *ccapi.PlayerMoveEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("PlayerMoveEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "from": wrapVec3(ev.From), "to": wrapVec3(ev.To),
			}, m))
		}), nil
	case "playerinteract", "interact":
		return ctx.Events.PlayerInteract(func(ev *ccapi.PlayerInteractEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("PlayerInteractEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger),
				"block":  wrapBlock(ev.Block),
				"face":   script.Int(int64(ev.Face)),
				"item":   wrapItem(ev.Item),
			}, m))
		}), nil
	case "playerdamage", "damage":
		return ctx.Events.PlayerDamage(func(ev *ccapi.PlayerDamageEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			m["setAmount"] = func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				ev.SetAmount(float32(script.ArgNum(args, 1, float64(ev.Amount))))
				return nil, nil
			}
			invoke(makeEventObj("PlayerDamageEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "cause": script.Str(ev.Cause), "amount": script.Num(float64(ev.Amount)),
			}, m))
		}), nil
	case "entitydamagebyentity":
		return ctx.Events.EntityDamageByEntity(func(ev *ccapi.EntityDamageByEntityEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			m["setAmount"] = func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				ev.SetAmount(float32(script.ArgNum(args, 1, float64(ev.Amount))))
				return nil, nil
			}
			invoke(makeEventObj("EntityDamageByEntityEvent", map[string]script.Value{
				"attackerName": script.Str(ev.AttackerName), "attackerEID": script.Int(ev.AttackerEID),
				"victimName": script.Str(ev.VictimName), "victimEID": script.Int(ev.VictimEID),
				"amount": script.Num(float64(ev.Amount)),
			}, m))
		}), nil
	case "playerdeath", "death":
		return ctx.Events.PlayerDeath(func(ev *ccapi.PlayerDeathEvent) {
			m := map[string]script.GoFunc{
				"setMessage": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
					ev.SetMessage(script.ArgStr(args, 1, ""))
					return nil, nil
				},
				"setKeepInventory": func(_ *script.VM, args []script.Value) ([]script.Value, error) {
					ev.KeepInventory = script.ArgBool(args, 1, true)
					return nil, nil
				},
			}
			invoke(makeEventObj("PlayerDeathEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "message": script.Str(ev.Message), "keepInventory": script.Bool(ev.KeepInventory),
			}, m))
		}), nil
	case "playerrespawn", "respawn":
		return ctx.Events.PlayerRespawn(func(ev *ccapi.PlayerRespawnEvent) {
			invoke(makeEventObj("PlayerRespawnEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "pos": wrapVec3(ev.Position),
			}, nil))
		}), nil
	case "playerdropitem", "dropitem":
		return ctx.Events.PlayerDropItem(func(ev *ccapi.PlayerDropItemEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("PlayerDropItemEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "item": wrapItem(ev.Item),
			}, m))
		}), nil
	case "playerpickupitem", "pickupitem":
		return ctx.Events.PlayerPickupItem(func(ev *ccapi.PlayerPickupItemEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("PlayerPickupItemEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "item": wrapItem(ev.Item),
			}, m))
		}), nil
	case "playerconsume", "consume":
		return ctx.Events.PlayerConsume(func(ev *ccapi.PlayerConsumeEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("PlayerConsumeEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "item": wrapItem(ev.Item),
			}, m))
		}), nil
	case "playerworldchange", "worldchange":
		return ctx.Events.PlayerWorldChange(func(ev *ccapi.PlayerWorldChangeEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("PlayerWorldChangeEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "from": script.Str(ev.From), "to": script.Str(ev.To),
			}, m))
		}), nil
	case "commandpreprocess", "command":
		return ctx.Events.CommandPreprocess(func(ev *ccapi.CommandPreprocessEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			m["setCommand"] = func(_ *script.VM, args []script.Value) ([]script.Value, error) {
				ev.SetCommand(script.ArgStr(args, 1, ""))
				return nil, nil
			}
			invoke(makeEventObj("CommandPreprocessEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "command": script.Str(ev.Command),
			}, m))
		}), nil
	case "blockbreak":
		return ctx.Events.BlockBreak(func(ev *ccapi.BlockBreakEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("BlockBreakEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "block": wrapBlock(ev.Block),
			}, m))
		}), nil
	case "blockplace":
		return ctx.Events.BlockPlace(func(ev *ccapi.BlockPlaceEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("BlockPlaceEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "block": wrapBlock(ev.Block),
			}, m))
		}), nil
	case "containeropen":
		return ctx.Events.ContainerOpen(func(ev *ccapi.ContainerOpenEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("ContainerOpenEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "x": script.Int(int64(ev.X)), "y": script.Int(int64(ev.Y)), "z": script.Int(int64(ev.Z)), "blockId": script.Int(int64(ev.BlockID)),
			}, m))
		}), nil
	case "containerclose":
		return ctx.Events.ContainerClose(func(ev *ccapi.ContainerCloseEvent) {
			invoke(makeEventObj("ContainerCloseEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "x": script.Int(int64(ev.X)), "y": script.Int(int64(ev.Y)), "z": script.Int(int64(ev.Z)), "blockId": script.Int(int64(ev.BlockID)),
			}, nil))
		}), nil
	case "signchange":
		return ctx.Events.SignChange(func(ev *ccapi.SignChangeEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			lines := script.NewTable()
			for i, ln := range ev.Lines {
				lines.SetInt(i+1, script.Str(ln))
			}
			invoke(makeEventObj("SignChangeEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger), "x": script.Int(int64(ev.X)), "y": script.Int(int64(ev.Y)), "z": script.Int(int64(ev.Z)), "lines": script.Tbl(lines),
			}, m))
		}), nil
	case "entityexplode", "explode":
		return ctx.Events.EntityExplode(func(ev *ccapi.EntityExplodeEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("EntityExplodeEvent", map[string]script.Value{
				"x": script.Num(float64(ev.X)), "y": script.Num(float64(ev.Y)), "z": script.Num(float64(ev.Z)),
				"radius": script.Num(float64(ev.Radius)), "breakBlocks": script.Bool(ev.BreakBlocks),
			}, m))
		}), nil
	case "weatherchange":
		return ctx.Events.WeatherChange(func(ev *ccapi.WeatherChangeEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("WeatherChangeEvent", map[string]script.Value{
				"from": script.Str(ev.From), "to": script.Str(ev.To),
			}, m))
		}), nil
	case "mobspawn":
		return ctx.Events.MobSpawn(func(ev *ccapi.MobSpawnEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("MobSpawnEvent", map[string]script.Value{
				"entityId": script.Int(int64(ev.EntityID)), "species": script.Int(int64(ev.Species)),
				"x": script.Num(float64(ev.X)), "y": script.Num(float64(ev.Y)), "z": script.Num(float64(ev.Z)), "baby": script.Bool(ev.Baby),
			}, m))
		}), nil
	case "mobdeath":
		return ctx.Events.MobDeath(func(ev *ccapi.MobDeathEvent) {
			invoke(makeEventObj("MobDeathEvent", map[string]script.Value{
				"entityId": script.Int(int64(ev.EntityID)), "species": script.Int(int64(ev.Species)),
				"x": script.Num(float64(ev.X)), "y": script.Num(float64(ev.Y)), "z": script.Num(float64(ev.Z)),
			}, nil))
		}), nil
	case "projectilehit":
		return ctx.Events.ProjectileHit(func(ev *ccapi.ProjectileHitEvent) {
			invoke(makeEventObj("ProjectileHitEvent", map[string]script.Value{
				"shooterEID": script.Int(ev.ShooterEID), "kind": script.Str(ev.Kind),
				"x": script.Num(float64(ev.X)), "y": script.Num(float64(ev.Y)), "z": script.Num(float64(ev.Z)), "hitEID": script.Int(ev.HitEID),
			}, nil))
		}), nil
	case "npcinteract":
		return ctx.Events.NPCInteract(func(ev *ccapi.NPCInteractEvent) {
			m := cancellableMethods(ev.Cancel, ev.SetCancelled, ev.Cancelled)
			invoke(makeEventObj("NPCInteractEvent", map[string]script.Value{
				"player": wrapPlayer(ev.Player, vm, ctx.Logger),
				"npc":    wrapNPC(ev.NPC, vm, ctx.Logger),
			}, m))
		}), nil
	default:
		return nil, fmt.Errorf("unknown event name %q", eventName)
	}
}
