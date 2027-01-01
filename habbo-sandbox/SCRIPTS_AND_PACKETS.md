# Habbo Origins — Legacy Scripts & Outgoing Packets Reference (Heuristic)

Auto-generated (read-only) from `tests\unpacked-runtime\scripts.bin` (`HLSI` v1, decrypted from `clients\Studio\runtime.pack`).

> **Status:** the 662-name list below is a legacy raw-byte heuristic, not a complete protocol inventory. Use the validated AST-derived `tests/protocol.json` and the limitations in `tests/RUNTIME_DATA_AUDIT.md` instead.

## Summary

- **Total Scripts:** `1,293` across `108` casts (`22,879` total handlers)
- **Legacy Heuristic Outgoing Client → Server Packet Candidates:** `662` (`612` registered in `regMsgList`, `439` called directly via `send()`); not a complete inventory—see `tests/protocol.json`
- **How they work together:** Each cast (`fuse_client`, `hh_entry`, `hh_room`, `hh_ig`, `hh_fishing`, etc.) holds Lingo scripts (`movie`, `parent` classes, and `behavior` scripts). When you do something in the client (login, walk, chat, place furni, join a game), a script calls `send("<PACKET_NAME>", ...)` on `Connection Instance Class`, which encodes the command registered in `regMsgList` and transmits it over the C++ socket/TLS layer.

## Quick Reference (Table of Contents)

### Part 1: Outgoing Packets (Client → Server)
- [Login, Auth, Account & Handshake (76)](#login-auth-account--handshake-76)
- [Room Navigation, Movement & Chat (156)](#room-navigation-movement--chat-156)
- [Furniture, Inventory, Trading, Catalog & Blueprints (124)](#furniture-inventory-trading-catalog--blueprints-124)
- [Friends, Messenger, Groups & Keystone Social (68)](#friends-messenger-groups--keystone-social-68)
- [Games, Quests, Fishing, Gardening & Events (85)](#games-quests-fishing-gardening--events-85)
- [Moderation, Help (CFH) & Misc (153)](#moderation-help-cfh--misc-153)

### Part 2: All 1,293 Scripts (108 Casts)
[`hh_room` (291)](#hh_room-291-scripts) · [`hh_ig` (119)](#hh_ig-119-scripts) · [`fuse_client` (79)](#fuse_client-79-scripts) · [`hh_game_bb` (42)](#hh_game_bb-42-scripts) · [`hh_shared` (42)](#hh_shared-42-scripts) · [`hh_room_utils` (41)](#hh_room_utils-41-scripts) · [`hh_ig_gamesys` (29)](#hh_ig_gamesys-29-scripts) · [`hh_gamesys` (26)](#hh_gamesys-26-scripts) · [`hh_bbinterface` (24)](#hh_bbinterface-24-scripts) · [`hh_ig_game_bb` (24)](#hh_ig_game_bb-24-scripts) · [`hh_ig_game_snowwar` (22)](#hh_ig_game_snowwar-22-scripts) · [`hh_cat_code` (21)](#hh_cat_code-21-scripts) · [`hh_fishing` (20)](#hh_fishing-20-scripts) · [`hh_window_tool` (20)](#hh_window_tool-20-scripts) · [`hh_room_private` (19)](#hh_room_private-19-scripts) · [`hh_room_pool` (17)](#hh_room_pool-17-scripts) · [`hh_ig_game_expedition` (16)](#hh_ig_game_expedition-16-scripts) · [`hh_cooking` (15)](#hh_cooking-15-scripts) · [`hh_room_ui` (15)](#hh_room_ui-15-scripts) · [`hh_challenges` (14)](#hh_challenges-14-scripts) · [`hh_dev` (14)](#hh_dev-14-scripts) · [`hh_ig_game_duck` (14)](#hh_ig_game_duck-14-scripts) · [`hh_ig_game_olympus` (14)](#hh_ig_game_olympus-14-scripts) · [`hh_human` (13)](#hh_human-13-scripts) · [`hh_ig_game_agility` (13)](#hh_ig_game_agility-13-scripts) · [`hh_ig_game_outbreak` (13)](#hh_ig_game_outbreak-13-scripts) · [`hh_paalu` (13)](#hh_paalu-13-scripts) · [`hh_friend_list` (12)](#hh_friend_list-12-scripts) · [`hh_interface` (12)](#hh_interface-12-scripts) · [`hh_soundmachine` (12)](#hh_soundmachine-12-scripts) · [`hh_entry` (11)](#hh_entry-11-scripts) · [`hh_expeditions` (10)](#hh_expeditions-10-scripts) · [`hh_messenger` (10)](#hh_messenger-10-scripts) · [`hh_room_terrace` (10)](#hh_room_terrace-10-scripts) · [`hh_ig_game_construction` (9)](#hh_ig_game_construction-9-scripts) · [`hh_navigator` (8)](#hh_navigator-8-scripts) · [`hh_bulletin` (7)](#hh_bulletin-7-scripts) · [`hh_entry_init` (7)](#hh_entry_init-7-scripts) · [`hh_construction` (6)](#hh_construction-6-scripts) · [`hh_games` (6)](#hh_games-6-scripts) · [`hh_ig_game_food` (6)](#hh_ig_game_food-6-scripts) · [`hh_ig_game_pod` (6)](#hh_ig_game_pod-6-scripts) · [`hh_photo` (6)](#hh_photo-6-scripts) · [`hh_purse` (6)](#hh_purse-6-scripts) · [`hh_registrat` (6)](#hh_registrat-6-scripts) · [`hh_room_floorlobbies` (6)](#hh_room_floorlobbies-6-scripts) · [`hh_room_neopia` (6)](#hh_room_neopia-6-scripts) · [`hh_room_park` (6)](#hh_room_park-6-scripts) · [`hh_buffer` (5)](#hh_buffer-5-scripts) · [`hh_recycler` (5)](#hh_recycler-5-scripts) · [`hh_room_picnic` (5)](#hh_room_picnic-5-scripts) · [`hh_room_picnic_autumn` (5)](#hh_room_picnic_autumn-5-scripts) · [`hh_room_picnic_blossom` (5)](#hh_room_picnic_blossom-5-scripts) · [`hh_room_picnic_pirate` (5)](#hh_room_picnic_pirate-5-scripts) · [`hh_roomdimmer` (5)](#hh_roomdimmer-5-scripts) · [`habbo` (4)](#habbo-4-scripts) · [`habbo-xl` (4)](#habbo-xl-4-scripts) · [`hh_dynamic_downloader` (4)](#hh_dynamic_downloader-4-scripts) · [`hh_farming` (4)](#hh_farming-4-scripts) · [`hh_kiosk_room` (4)](#hh_kiosk_room-4-scripts) · [`hh_club` (3)](#hh_club-3-scripts) · [`hh_entry_base` (3)](#hh_entry_base-3-scripts) · [`hh_poll` (3)](#hh_poll-3-scripts) · [`hh_room_rooftop` (3)](#hh_room_rooftop-3-scripts) · [`hh_room_rooftop_hw08` (3)](#hh_room_rooftop_hw08-3-scripts) · [`hh_room_rooftop_xms08` (3)](#hh_room_rooftop_xms08-3-scripts) · [`hh_room_sunsetcafe` (3)](#hh_room_sunsetcafe-3-scripts) · [`hh_shutter_showdown` (3)](#hh_shutter_showdown-3-scripts) · [`hh_entry_br` (2)](#hh_entry_br-2-scripts) · [`hh_entry_es` (2)](#hh_entry_es-2-scripts) · [`hh_entry_ru` (2)](#hh_entry_ru-2-scripts) · [`hh_entry_uk` (2)](#hh_entry_uk-2-scripts) · [`hh_entry_us` (2)](#hh_entry_us-2-scripts) · [`hh_pets` (2)](#hh_pets-2-scripts) · [`hh_pets_common` (2)](#hh_pets_common-2-scripts) · [`hh_room_gamehall` (2)](#hh_room_gamehall-2-scripts) · [`hh_room_hallway` (2)](#hh_room_hallway-2-scripts) · [`hh_room_landscapes` (2)](#hh_room_landscapes-2-scripts) · [`hh_room_lobby` (2)](#hh_room_lobby-2-scripts) · [`hh_room_lobby_xms08` (2)](#hh_room_lobby_xms08-2-scripts) · [`hh_room_starlounge` (2)](#hh_room_starlounge-2-scripts) · [`hh_room_starlounge bug` (2)](#hh_room_starlounge-bug-2-scripts) · [`hh_room_starlounge_cloudy` (2)](#hh_room_starlounge_cloudy-2-scripts) · [`hh_room_theater_xmas` (2)](#hh_room_theater_xmas-2-scripts) · [`empty` (1)](#empty-1-scripts) · [`hh_human_acc_chest` (1)](#hh_human_acc_chest-1-scripts) · [`hh_patch_br` (1)](#hh_patch_br-1-scripts) · [`hh_room_bar` (1)](#hh_room_bar-1-scripts) · [`hh_room_cinema` (1)](#hh_room_cinema-1-scripts) · [`hh_room_clubmammoth` (1)](#hh_room_clubmammoth-1-scripts) · [`hh_room_den` (1)](#hh_room_den-1-scripts) · [`hh_room_disco` (1)](#hh_room_disco-1-scripts) · [`hh_room_disco_nokia` (1)](#hh_room_disco_nokia-1-scripts) · [`hh_room_floatinggarden` (1)](#hh_room_floatinggarden-1-scripts) · [`hh_room_kitchen` (1)](#hh_room_kitchen-1-scripts) · [`hh_room_old_skool` (1)](#hh_room_old_skool-1-scripts) · [`hh_room_orient` (1)](#hh_room_orient-1-scripts) · [`hh_room_orient_hw08` (1)](#hh_room_orient_hw08-1-scripts) · [`hh_room_space_cafe` (1)](#hh_room_space_cafe-1-scripts) · [`hh_room_sport` (1)](#hh_room_sport-1-scripts) · [`hh_room_sun_terrace_xms08` (1)](#hh_room_sun_terrace_xms08-1-scripts) · [`hh_room_sun_xms08` (1)](#hh_room_sun_xms08-1-scripts) · [`hh_room_theater` (1)](#hh_room_theater-1-scripts) · [`hh_room_theater_easter` (1)](#hh_room_theater_easter-1-scripts) · [`hh_room_theater_halloween` (1)](#hh_room_theater_halloween-1-scripts) · [`hh_room_theater_hbowood` (1)](#hh_room_theater_hbowood-1-scripts) · [`hh_room_tv_studio_general` (1)](#hh_room_tv_studio_general-1-scripts) · [`hh_room_tv_studio_viva` (1)](#hh_room_tv_studio_viva-1-scripts)

---

## Part 1: Outgoing Packets (Client → Server)

### Login, Auth, Account & Handshake (76)
*Connects the client, performs Diffie-Hellman/RC4 crypto setup, logs in (email/password, Steam, Google, Apple, SSO, TOTP), and manages account settings/purchases.*

| Packet Name | Source | Used In (Cast / Script) |
| --- | --- | --- |
| `ACCOUNT_EMAIL_CODE` | regMsgList | `hh_entry/Sign In Methods Class` |
| `ACCOUNT_EMAIL_SET` | regMsgList | `hh_entry/Sign In Methods Class` |
| `ACCOUNT_REAUTH` | regMsgList | `hh_entry/Sign In Methods Class` |
| `APPLE_GET_PRODUCTS` | regMsgList | `hh_purse/Purse Handler Class` |
| `APPLE_LOGIN` | reg + send | `hh_entry/Login Handler Class` |
| `APPLE_PURCHASE` | regMsgList | `hh_purse/Purse Handler Class` |
| `APPROVEEMAIL` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `APPROVENAME` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue pets Class`, `hh_registrat/Registration Handler Class` |
| `APPROVE_COVER` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `APPROVE_PASSWORD` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `APPROVE_RECYCLED_FURNI` | reg + send | `hh_recycler/Recycler Component Class`, `hh_recycler/Recycler Handler Class` |
| `ATTEMPT_TO_REGISTER_FOR_DERBY` | reg + send | `hh_fishing/Fishing Handler Class`, `hh_fishing/Fishing Interface Class` |
| `BEGIN_CURRENCY_CONVERSION` | regMsgList | `hh_purse/Purse Handler Class` |
| `BOOK_GET_PAGES` | send() | `hh_room/Writable Book Class` |
| `CHAT_TYPING` | reg + send | `hh_room/Room Handler Class`, `hh_room/Say Typing Class` |
| `EJECT_SOUND_PACKAGE` | reg + send | `hh_soundmachine/SoundMachine Component Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `FRIENDS_CHAT_TYPING` | send() | `hh_room/Friends Chat Class` |
| `GAME_CLOCK_PONG` | send() | `hh_room/Game Kit Manager Class` |
| `GENERATEKEY` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `GET_ACCOUNT_PREFERENCES` | regMsgList | `hh_entry/Login Handler Class` |
| `GET_ACCOUNT_STANDING` | regMsgList | `hh_entry/Login Handler Class` |
| `GET_PAGE_ARTICLES` | reg + send | `hh_bulletin/Bulletin Handler Class`, `hh_bulletin/Bulletin Interface Class` |
| `GET_PASSWORD` | regMsgList | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `GET_SESSION_PARAMETERS` | regMsgList | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `GET_SNAP_CHALLENGE` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `GET_SNAP_NOTICE` | reg + send | `hh_bulletin/Bulletin Handler Class`, `hh_entry/Login Component Class` |
| `GET_SNAP_PARTICIPATION` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `GET_SNAP_SHOWCASE` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `GET_SNAP_VOTING` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `GOOGLE_LOGIN` | reg + send | `hh_entry/Login Handler Class` |
| `INIT_CRYPTO` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `INSERT_SOUND_PACKAGE` | reg + send | `hh_soundmachine/SoundMachine Component Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `MESSAGETOCALLER` | reg + send | `hh_shared/Hobba Component Class`, `hh_shared/Hobba Handler Class` |
| `MESSENGER_GETMESSAGES` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_REPORTMESSAGE` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `OPEN_SNAP_CAMERA` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `ORIGINS_IG_LOAD_STAGE_READY` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_PASSWORD_RESET` | reg + send | `hh_entry/Password Reset Class` |
| `ORIGINS_PASSWORD_RESET_CODE` | regMsgList | `hh_entry/Password Reset Class` |
| `PARENT_EMAIL_REQUIRED` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `PONG` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `PUSH_DEVICE_REGISTER` | reg + send | `hh_entry/Push Manager Class` |
| `PUSH_DEVICE_UNREGISTER` | reg + send | `hh_entry/Push Manager Class` |
| `REGISTER` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `REGISTRATION_AGE_VERIFICATION_REQUIRED_CHECK` | regMsgList | `hh_registrat/Registration Handler Class` |
| `RESUME_PREVIOUS_ROOM_SESSION` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `SECRETKEY` | regMsgList | `hh_entry/Login Handler Class` |
| `SEND_PARENT_EMAIL` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `SNAP_REPORT` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `SNAP_SKIP` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `SNAP_VOTE` | regMsgList | `hh_shutter_showdown/TheSnap Handler Class` |
| `SNOWCUP_GET_STANDINGS` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_PING` | reg + send | `hh_ig/IG Handler Class` |
| `SSO` | reg + send | `hh_entry_init/Login Component Class`, `hh_entry_init/Login Handler Class` |
| `STEAM_FINALIZE_TRANSACTION` | reg + send | `hh_purse/Purse Component Class`, `hh_purse/Purse Handler Class` |
| `STEAM_GET_CLUB_PRODUCTS` | regMsgList | `hh_club/Club Handler Class` |
| `STEAM_GET_CREDIT_PRODUCTS` | regMsgList | `hh_purse/Purse Handler Class` |
| `STEAM_INIT_TRANSACTION` | reg + send | `hh_club/Club Interface Class`, `hh_purse/Purse Handler Class`, `hh_purse/Purse Interface Class` |
| `STEAM_LOGIN` | reg + send | `hh_entry/Login Handler Class` |
| `STEAM_OPENID_LINK` | regMsgList | `hh_entry/Login Handler Class` |
| `STEAM_OPENID_LOGIN` | regMsgList | `hh_entry/Login Handler Class` |
| `STEAM_OPENID_LOGIN_WITH_TOKEN` | reg + send | `hh_entry/Login Handler Class` |
| `STORAGE_BUY_DISK` | send() | `hh_room/Storage System Class` |
| `STORAGE_BUY_DISK_CREDITS` | send() | `hh_room/Storage System Class` |
| `STORAGE_CLOSE` | send() | `hh_room/Storage System Class` |
| `STORAGE_DISK` | send() | `hh_room/Storage System Class` |
| `STORAGE_OPEN` | send() | `hh_room/Storage System Class` |
| `STORAGE_PIN` | send() | `hh_room/Storage System Class` |
| `STORAGE_RENAME` | send() | `hh_room/Storage System Class` |
| `TOKEN_LOGIN` | reg + send | `hh_entry/Login Handler Class` |
| `TOTP_EMAIL_REQUIRED` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `TRY_LOGIN` | reg + send | `hh_entry/Login Handler Class`, `hh_entry/Login Interface Class`, `hh_entry_init/Login Component Class` (+1 more) |
| `UNIQUEID` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `UPDATE_ACCOUNT` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `VALIDATE_PARENT_EMAIL` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `VERSIONCHECK` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |

### Room Navigation, Movement & Chat (156)
*Enters/leaves rooms, creates or updates flat settings, moves/rotates/dances/waves your avatar, and sends chat, shouts, whispers, or typing indicators.*

| Packet Name | Source | Used In (Cast / Script) |
| --- | --- | --- |
| `ACCEPT_WING_INVITE` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `ACTIVATE_AVATAR_EFFECT` | reg + send | `hh_room_ui/Effect Inventory Class` |
| `ADD_FAVORITE_ROOM` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `ADD_TO_CUSTOM_FILTER` | reg + send | `hh_registrat/Ignore List Class`, `hh_room/Room Handler Class` |
| `ADD_WING_GUEST` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `ASSIGNRIGHTS` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class`, `hh_room_ui/Room Object Displayer Class` |
| `AVATAR_GESTURE` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `BANUSER` | send() | `hh_room_ui/Room Object Displayer Class` |
| `BLUEPRINT_MARKET_SEARCH` | regMsgList | `hh_room/Room Handler Class` |
| `CALENDAR_OPEN_DOOR` | send() | `hh_room/Christmas Calendar Class` |
| `CARRYDRINK` | reg + send | `hh_room/Furniture Fridge Class`, `hh_room/Furniture IcecreamMachine Class`, `hh_room/Furniture Samovar Class` (+17 more) |
| `CARRYITEM` | reg + send | `hh_photo/ORIGNIAL Photo Interface Class`, `hh_photo/Photo Interface Class`, `hh_room/Room Handler Class` |
| `CHAT` | regMsgList | `hh_room/Room Handler Class`, `hh_room_utils/Chat Manager` |
| `CLAIM_COMMUNITY_GOAL_REWARD` | reg + send | `hh_entry/Login Handler Class`, `hh_interface/Challenge Manager Class` |
| `CREATEFLAT` | send() | `hh_kiosk_room/RoomKiosk Component Class` |
| `CREATE_ROOMEVENT` | send() | `hh_room_utils/RoomEvent Browser Class` |
| `CREATE_WING` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `DANCE` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class`, `hh_room_ui/Room Object Displayer Class` |
| `DECLINE_WING_INVITE` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `DELETEFLAT` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `DELETE_WING` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `DEL_FAVORITE_ROOM` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `DOORGOIN` | reg + send | `hh_room/Furniture Teleport2 Class`, `hh_room/Room Handler Class` |
| `EDIT_ROOMEVENT` | send() | `hh_room_utils/RoomEvent Browser Class` |
| `ENTER_ONEWAY_DOOR` | send() | `hh_room/Furniture OneWayDoor Class` |
| `FLATPROPBYITEM` | reg + send | `hh_room/Container Hand Class`, `hh_room/Room Handler Class`, `hh_room_utils/Container Hand Class` |
| `FRIENDLIST_REMOVEFRIEND` | reg + send | `hh_friend_list/Friend List Component Class`, `hh_friend_list/Friend List Handler Class` |
| `FRIENDS_CHAT_POLL` | send() | `hh_room/Friends Chat Class` |
| `GAME_CHAT` | reg + send | `hh_ig/IG BottomBarUI Class`, `hh_ig_game_bb/BB Bottombar Class`, `hh_ig_game_snowwar/Snowwar Statusbar Class` (+1 more) |
| `GAME_STOP` | send() | `hh_room/Game Kit Manager Class` |
| `GETDOORFLAT` | reg + send | `hh_room/Furniture Teleport2 Class`, `hh_room/Room Handler Class` |
| `GETFLATCAT` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GETFLATINFO` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GETROOMAD` | regMsgList | `hh_room/Room Handler Class` |
| `GETUSERFLATCATS` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_BANNED_ROOM_USERS` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GET_COMMUNITY_CHALLENGE_PROGRESS` | regMsgList | `hh_entry/Login Handler Class` |
| `GET_CUSTOM_FILTER_LIST` | regMsgList | `hh_room/Room Handler Class` |
| `GET_HOBBA_BAN_EVIDENCE` | reg + send | `hh_shared/Hobba Handler Class`, `hh_shared/Hobba Interface Class` |
| `GET_OWN_WING_FLATS` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_RECOMMENDED_ROOMS` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_ROOM_COVER` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GET_ROOM_NUMBERS` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_ROOM_OWNER_STATS` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_WING_CONTENTS` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GET_WING_INFO` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GET_WING_INVITES` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_WING_LIST` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GOTOFLAT` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class` |
| `GOVIADOOR` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class` |
| `INTODOOR` | reg + send | `hh_room/Furniture Teleport2 Class`, `hh_room/Room Handler Class` |
| `JUMPPERF` | reg + send | `hh_room_pool/Pellehyppy Component Class`, `hh_room_pool/Pellehyppy Handler Class` |
| `JUMPSTART` | regMsgList | `hh_room_pool/Pellehyppy Handler Class` |
| `KEYSTONE_CLOSE_ROOM_ROLE_HOLDERS` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_COPY_ROOM_ROLES` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_DECLINE_ROOM_INVITE` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_DELETE_ROOM_ROLE` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_GET_FRIEND_ROOM_TIMES` | regMsgList | `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_GET_ROOM_INVITE_STATE` | regMsgList | `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_GET_ROOM_ROLES` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_GET_ROOM_ROLE_HOLDER` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_GET_ROOM_ROLE_HOLDERS` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_INVITE_TO_ROOM` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_REMOVE_ROOM_ROLE_HOLDERS` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_SAVE_ROOM_ROLE` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_SET_ALLOW_ROOM_INVITES` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_SET_ROOM_ROLE_EVERYONE` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_SET_ROOM_ROLE_HOLDER` | reg + send | `hh_room/Room Roles Manager Class` |
| `KEYSTONE_SET_SHOW_CREW_ROOM` | send() | `hh_room/Welcome Crew Class` |
| `KEYSTONE_SET_SHOW_ROOM_TIME` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KICKPLAYER` | reg + send | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_gamesys/Gamesystem Messagesender Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` (+1 more) |
| `KICKUSER` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class`, `hh_room_ui/Room Object Displayer Class` |
| `LEAVE_WING` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `LIKE_ROOM` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `LOOKTO` | reg + send | `hh_kiosk_room/Roommatic Class`, `hh_room/Furniture Fishing Hole Class`, `hh_room/Furniture Fridge Class` (+21 more) |
| `MARKET_STALL_SEARCH` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MESSENGER_HABBOSEARCH` | reg + send | `hh_friend_list/Friend List Component Class`, `hh_friend_list/Friend List Handler Class` |
| `MESSENGER_REMOVEBUDDY` | reg + send | `hh_messenger/Buddy Massremove Class`, `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MOVE` | reg + send | `hh_bbinterface/bb_arena_0 Class`, `hh_bbinterface/bb_arena_1 Class`, `hh_bbinterface/bb_arena_2 Class` (+26 more) |
| `MOVEITEM` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `MOVESTUFF` | reg + send | `hh_room/Active Object Class`, `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `MOVESTUFF3D` | reg + send | `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `MSG_ROOMDIMMER_CHANGE_STATE` | reg + send | `hh_roomdimmer/Roomdimmer Component Class`, `hh_roomdimmer/Roomdimmer Handler Class` |
| `MSG_ROOMDIMMER_GET_PRESETS` | reg + send | `hh_roomdimmer/Roomdimmer Component Class`, `hh_roomdimmer/Roomdimmer Handler Class` |
| `MSG_ROOMDIMMER_SET_PRESET` | reg + send | `hh_roomdimmer/Roomdimmer Component Class`, `hh_roomdimmer/Roomdimmer Handler Class` |
| `NAVIGATE` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `ORIGINS_BUILDER_CARRY` | reg + send | `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `ORIGINS_GET_PUBLIC_ROOM_INFO` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `ORIGINS_GET_ROOM_COMPETITIONS` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_GET_ROOM_COMPETITION_ARCHIVE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_GET_ROOM_COMPETITION_JUDGING` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_GET_ROOM_COMPETITION_REVIEW` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_GET_ROOM_COMPETITION_STATUS` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_IG_GAME_CHAT` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_KICK_USER` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_ROOM_GAME_STATUS` | reg + send | `hh_ig/IG Handler Class`, `hh_room/Room Handler Class` |
| `ORIGINS_IG_STOP_OBSERVING_GAME` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_JUDGE_ROOM_COMPETITION_SUBMISSION` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_MOVE` | reg + send | `hh_challenges/Cleanup Minigame Class`, `hh_room/Furniture Bath Class`, `hh_room/Furniture Toilet Class` (+3 more) |
| `ORIGINS_MOVE_FURNI_GROUP` | reg + send | `hh_room/Bulk Furniture Mover Class`, `hh_room/Room Handler Class` |
| `ORIGINS_MOVE_TO_FURNITURE` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class` |
| `ORIGINS_MOVE_TO_SURFACE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_MOVE_WALL_ITEM_GROUP` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_FIND_AUTOMATED_EVENT` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_FIND_EVENT_ROOM` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_FIND_SOCIAL_ROOM` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_REQUEST_FURNITURE_GUIDANCE` | reg + send | `hh_room/Reward Track Class`, `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_REQUEST_GARDENING_GUIDANCE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_REQUEST_TASK_WINDOW` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_RESTORE_GUIDE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_SELECT_TASK` | reg + send | `hh_room/Reward Track Class`, `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_START_SCENE` | reg + send | `hh_room/Reward Track Class`, `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_START_WOBBLE_PRACTICE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_TASK_WINDOW_ACTION` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_ONBOARDING_TASK_WINDOW_PREFERENCE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_REMOVE_USER_TITLE` | regMsgList | `hh_registrat/Registration Handler Class` |
| `ORIGINS_REVIEW_ROOM_COMPETITION_SUBMISSION` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_ROOM_MODEL_SAVE` | send() | `hh_kiosk_room/RoomKiosk Component Class` |
| `ORIGINS_SANDBOX_PLACE_ROOM_ITEM` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue Handler Class`, `hh_room/Room Handler Class` |
| `ORIGINS_SUBMIT_ROOM_TO_COMPETITION` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_VISIT_MY_ROOM_COMPETITION_SUBMISSION` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_VISIT_ROOM_COMPETITION_ARCHIVE` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_VISIT_ROOM_COMPETITION_SUBMISSION` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `ORIGINS_WITHDRAW_ROOM_COMPETITION_SUBMISSION` | reg + send | `hh_room/Room Competition Manager Class`, `hh_room/Room Handler Class` |
| `PURCHASE_WING_SLOT` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `RATEFLAT` | send() | `hh_room_ui/Room Info Class` |
| `REMOVEALLRIGHTS` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `REMOVEITEM` | reg + send | `hh_photo/ORIGINAL Photo Component Class`, `hh_photo/Photo Component Class`, `hh_room/PostIt Manager Class` (+2 more) |
| `REMOVERIGHTS` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class`, `hh_room_ui/Room Object Displayer Class` |
| `REMOVESTUFF` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `REMOVE_FROM_CUSTOM_FILTER` | reg + send | `hh_registrat/Ignore List Class`, `hh_room/Room Handler Class` |
| `REMOVE_JUKEBOX_DISC` | reg + send | `hh_soundmachine/Jukebox Manager Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `REMOVE_WING_GUEST` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `RENAME_WING` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `REORDER_WINGS` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `ROOMBAN` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `SEARCH_WING_FLATS` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `SETFLATCAT` | reg + send | `hh_kiosk_room/RoomKiosk Component Class`, `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `SETFLATINFO` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `SET_FLAT_WING` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `SET_ROOM_LISTED` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `SET_WING_VISIBILITY` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `SHOUT` | regMsgList | `hh_room/Room Handler Class`, `hh_room_utils/Chat Manager` |
| `SNOWCUP_REMOVE_MEMBER` | reg + send | `hh_ig/IG Handler Class` |
| `SPLASH_POSITION` | reg + send | `hh_room_pool/Pelle Player Class`, `hh_room_pool/Pellehyppy Handler Class` |
| `STOP` | reg + send | `hh_photo/ORIGNIAL Photo Interface Class`, `hh_photo/Photo Interface Class`, `hh_room/Room Handler Class` (+1 more) |
| `SWIMSUIT` | reg + send | `hh_room_pool/Pellehyppy Handler Class`, `hh_room_pool/Pellehyppy Interface Class`, `hh_room_terrace/Mountain Handler Class` (+1 more) |
| `TRADE_REMOVE_ITEM` | regMsgList | `hh_room/Room Handler Class` |
| `TRYFLAT` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class` |
| `UNBAN_ROOM_USER` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class`, `hh_room/Room Component Class` |
| `UNLIKE_ROOM` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `UPDATEFLAT` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `UPLOAD_ROOM_COVER` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `USE_AVATAR_EFFECT` | reg + send | `hh_room_ui/Effect Inventory Class` |
| `WAVE` | regMsgList | `hh_room/Room Handler Class` |
| `WHISPER` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class`, `hh_room_utils/Chat Manager` |

### Furniture, Inventory, Trading, Catalog & Blueprints (124)
*Places, moves, rotates, and picks up furni; opens/buys from the catalog, marketplace, or stamps shop; trades items; recycles furni; and creates/places room blueprints.*

| Packet Name | Source | Used In (Cast / Script) |
| --- | --- | --- |
| `ADDSTRIPITEM` | reg + send | `hh_room/Container Hand Class`, `hh_room/Item Object Class`, `hh_room/Room Handler Class` (+3 more) |
| `ADD_JUKEBOX_DISC` | reg + send | `hh_soundmachine/Jukebox Manager Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `BACKPACK_DISCARD_ITEM` | regMsgList | `hh_room/Room Handler Class` |
| `BACKPACK_USE_ITEM` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_BUY_MISSING` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_CAPTURE_QUOTE` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_CREATE` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_DELETE` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_MARKET_BUY` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_PLACE_CONFIRM` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_PLACE_QUOTE` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_PLACE_QUOTE_ADVANCED` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_PUBLISH` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_RENAME` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_REQUIREMENTS_REQUEST` | regMsgList | `hh_room/Room Handler Class` |
| `BLUEPRINT_UNPUBLISH` | regMsgList | `hh_room/Room Handler Class` |
| `BOOK_OPEN` | send() | `hh_room/Writable Book Class` |
| `BOOK_SAVE` | send() | `hh_room/Writable Book Class` |
| `BURN_SONG` | reg + send | `hh_soundmachine/SongList Manager Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `BUY_CART_ITEMS` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue Handler Class` |
| `BUY_SKILL_CART_ITEMS` | reg + send | `hh_cat_code/Catalogue Handler Class`, `hh_farming/Farming Component Class` |
| `BUY_WITH_STAMPS` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue Handler Class` |
| `CLAIM_REWARD_TRACK_PRIZE` | reg + send | `hh_room/Reward Track Class`, `hh_room/Room Handler Class` |
| `CLUB_GIFTS_GET` | regMsgList | `hh_purse/Purse Handler Class` |
| `CONFIRM_FURNI_RECYCLING` | reg + send | `hh_recycler/Recycler Component Class`, `hh_recycler/Recycler Handler Class` |
| `CONSTRUCTION_WORKSHOP_CANCEL` | reg + send | `hh_construction/Construction Handler Class` |
| `CONSTRUCTION_WORKSHOP_COLLECT` | reg + send | `hh_construction/Construction Handler Class` |
| `CONSTRUCTION_WORKSHOP_GET` | regMsgList | `hh_construction/Construction Handler Class` |
| `CONSTRUCTION_WORKSHOP_START` | reg + send | `hh_construction/Construction Handler Class` |
| `CONVERT_FURNI_TO_HABLOONS` | reg + send | `hh_room/Credit Redeem Confirmation Class`, `hh_room/Room Handler Class` |
| `DELETE_SONG` | reg + send | `hh_soundmachine/SongList Manager Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `DONATE_ITEMS` | reg + send | `hh_challenges/Challenges Handler Class`, `hh_challenges/Donation Minigame Class` |
| `EDIT_SONG` | reg + send | `hh_soundmachine/SongList Manager Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `EXCHANGE_CREDITS_TO_HABLOONS` | regMsgList | `hh_purse/Purse Handler Class` |
| `EXCHANGE_HABLOONS_TO_CREDITS` | regMsgList | `hh_purse/Purse Handler Class` |
| `FURNITURE_FINISH` | reg + send | `hh_room/Furniture Finishes Class`, `hh_room/Room Handler Class` |
| `GETPETSTAT` | regMsgList | `hh_room/Room Handler Class` |
| `GETSTRIP` | reg + send | `hh_room/Container Hand Class`, `hh_room/Object Mover Class`, `hh_room/Room Handler Class` (+5 more) |
| `GET_BACKPACK_DATA` | regMsgList | `hh_room/Room Handler Class` |
| `GET_BLUEPRINT_LIBRARY` | regMsgList | `hh_room/Room Handler Class` |
| `GET_CALENDAR_EVENTS` | regMsgList | `hh_bulletin/Bulletin Handler Class` |
| `GET_CREDITS` | regMsgList | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class`, `hh_purse/Purse Handler Class` |
| `GET_DISCOVERY` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_FURNI_RECYCLER_CONFIGURATION` | regMsgList | `hh_recycler/Recycler Handler Class` |
| `GET_FURNI_RECYCLER_STATUS` | regMsgList | `hh_recycler/Recycler Handler Class` |
| `GET_FURNI_REVISIONS` | regMsgList | `hh_dynamic_downloader/Dynamic Downloader Handler Class` |
| `GET_INFOSTAND_SHOP_ITEMS` | reg + send | `hh_room/Backpack Manager Class`, `hh_room/Reward Track Class`, `hh_room/Room Handler Class` (+1 more) |
| `GET_JUKEBOX_DISCS` | regMsgList | `hh_soundmachine/SoundMachine Handler Class` |
| `GET_SONG_INFO` | reg + send | `hh_soundmachine/SongList Manager Class`, `hh_soundmachine/SoundMachine Component Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `GET_SONG_LIST` | regMsgList | `hh_soundmachine/SoundMachine Handler Class` |
| `GET_SOUND_SETTING` | regMsgList | `hh_entry_init/Login Handler Class` |
| `GET_USER_SONG_DISCS` | regMsgList | `hh_soundmachine/SoundMachine Handler Class` |
| `G_ITEMS` | regMsgList | `hh_room/Room Handler Class` |
| `JUKEBOX_PLAYLIST_ADD` | reg + send | `hh_soundmachine/Jukebox Manager Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `KRAKEN_TRADE` | send() | `hh_fishing/Kraken Trade Class` |
| `MARKET_STALL_CLOSE` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_DELETE_OFFER` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_HISTORY` | reg + send | `hh_room/Market History Window Class`, `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_OPEN` | reg + send | `hh_room/Furniture Market Stall Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_PURCHASE_SLOT` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_SAVE_OFFER` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_SET_SIGN_TEXT` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_SHOWCASE_OFFER` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_STALL_TRADE` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `MARKET_TRADE` | reg + send | `hh_room/Market Manager Class`, `hh_room/Room Handler Class` |
| `NEW_SONG` | regMsgList | `hh_soundmachine/SoundMachine Handler Class` |
| `OPEN_MARKET` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `ORIGINS_FIND_STRIP_ITEM` | reg + send | `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `ORIGINS_FURNI_PLACEMENT_QUOTE` | reg + send | `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `ORIGINS_FURNI_SOURCES` | reg + send | `hh_room/Get One Class`, `hh_room/Room Handler Class` |
| `ORIGINS_FURNI_STALLS` | reg + send | `hh_room/Get One Class`, `hh_room/Room Handler Class` |
| `ORIGINS_PET_ADOPT` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_PET_FEED` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_PET_PLAY` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_PET_PLAYDATE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_PET_POUNCE` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `ORIGINS_PET_PROGRESS_GET` | reg + send | `hh_room/Pet Wishes Class`, `hh_room/Room Handler Class`, `hh_room/Room Interface Class` (+1 more) |
| `ORIGINS_PET_RELEASE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_PET_SEND` | reg + send | `hh_room/Pet Send Class`, `hh_room/Room Handler Class` |
| `ORIGINS_PET_STROKE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_PET_TRICK` | reg + send | `hh_room/Pet Moment Class`, `hh_room/Pet Play Panel Class`, `hh_room/Room Handler Class` |
| `ORIGINS_SANDBOX_PLACE_WALL_ITEM` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue Handler Class`, `hh_room/Room Handler Class` |
| `ORIGINS_SANDBOX_QUERY_FURNI_COUNT` | regMsgList | `hh_cat_code/Catalogue Handler Class` |
| `ORIGINS_SET_FURNI_LOCATION` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `ORIGINS_SET_WALL_ITEM_LOCATION` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `PLACEITEM` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `PLACESTUFF` | reg + send | `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `PLACESTUFF3D` | reg + send | `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `PRESENTOPEN` | reg + send | `hh_room/Package Card Class`, `hh_room/Room Handler Class` |
| `PURCHASE_CLOTHING` | reg + send | `hh_registrat/Registration Handler Class`, `hh_registrat/Registration Interface Class` |
| `PURCHASE_EXTERIOR` | send() | `hh_kiosk_room/RoomKiosk Interface Class` |
| `PURCHASE_FARMING_PRODUCT` | reg + send | `hh_farming/Farming Handler Class`, `hh_farming/Farming Interface Class` |
| `PURCHASE_FISHING_PRODUCT` | reg + send | `hh_fishing/Fishing Handler Class`, `hh_fishing/Fishing Interface Class` |
| `PURCHASE_HISTORY_GET` | regMsgList | `hh_purse/Purse Handler Class` |
| `PURCHASE_INFOSTAND_CUSTOMIZATION` | regMsgList | `hh_room/Room Handler Class` |
| `PURCHASE_NEOPIA_PRODUCT` | reg + send | `hh_room_neopia/Neopia Handler Class`, `hh_room_neopia/Neopia Interface Class` |
| `PURCHASE_PROFILE_BACKGROUND` | reg + send | `hh_shared/Hobba Handler Class`, `hh_shared/Profile Manager Class` |
| `PURCHASE_REFUND` | reg + send | `hh_purse/Purse Handler Class`, `hh_purse/Purse Interface Class` |
| `PURCHASE_REWARD_TRACK_PREMIUM` | reg + send | `hh_room/Reward Track Class`, `hh_room/Room Handler Class` |
| `QUEST_TRADER` | send() | `hh_room/Quest Trader Class` |
| `RESET_JUKEBOX` | regMsgList | `hh_soundmachine/SoundMachine Handler Class` |
| `SAVE_SONG_EDIT` | reg + send | `hh_soundmachine/SoundMachine Component Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `SAVE_SONG_NEW` | reg + send | `hh_soundmachine/SoundMachine Component Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `SCR_BUY` | reg + send | `hh_club/Club Component Class`, `hh_club/Club Handler Class` |
| `SETITEMDATA` | reg + send | `hh_room/PostIt Manager Class`, `hh_room/Room Handler Class` |
| `SETITEMSTATE` | reg + send | `hh_room/Item Object Extension Class`, `hh_room/Room Handler Class` |
| `SETSTUFFDATA` | reg + send | `hh_room/Active Object Class`, `hh_room/Active Object Extension Class`, `hh_room/Balloon Pop Confirmation Class` (+50 more) |
| `SET_SOUND_SETTING` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class`, `hh_room/Room Interface Class` (+1 more) |
| `SONG_EDIT_CLOSE` | regMsgList | `hh_soundmachine/SoundMachine Handler Class` |
| `START_FURNI_RECYCLING` | reg + send | `hh_recycler/Recycler Component Class`, `hh_recycler/Recycler Handler Class` |
| `TRADE_ACCEPT` | regMsgList | `hh_room/Room Handler Class` |
| `TRADE_ADDITEM` | regMsgList | `hh_room/Room Handler Class` |
| `TRADE_CLOSE` | regMsgList | `hh_room/Room Handler Class` |
| `TRADE_CONFIRM_ACCEPT` | regMsgList | `hh_room/Room Handler Class` |
| `TRADE_CONFIRM_DECLINE` | regMsgList | `hh_room/Room Handler Class` |
| `TRADE_OPEN` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `TRADE_UNACCEPT` | regMsgList | `hh_room/Room Handler Class` |
| `TREASURE_MAP_TRADE_ACCEPT` | regMsgList | `hh_room/Room Handler Class` |
| `TREASURE_MAP_TRADE_CANCEL` | regMsgList | `hh_room/Room Handler Class` |
| `TREASURE_MAP_TRADE_FRAGMENT` | regMsgList | `hh_room/Room Handler Class` |
| `TREASURE_MAP_TRADE_WITH` | regMsgList | `hh_room/Room Handler Class` |
| `UPGRADE_BACKPACK` | regMsgList | `hh_room/Room Handler Class` |
| `USEFURNITURE` | send() | `hh_room/Furniture StudyDesk Class` |
| `USEITEM` | reg + send | `hh_photo/ORIGNIAL Photo Interface Class`, `hh_photo/Photo Interface Class`, `hh_room/Room Handler Class` |

### Friends, Messenger, Groups & Keystone Social (68)
*Manages friend requests, buddy list, console/instant messages, room/game invites, profiles, badges, and Origins Keystone social/role features.*

| Packet Name | Source | Used In (Cast / Script) |
| --- | --- | --- |
| `CONSTRUCTION_CREW` | reg + send | `hh_construction/Construction Handler Class` |
| `FINDUSER` | reg + send | `hh_cat_code/Holofriend Finder Class`, `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` (+1 more) |
| `FOLLOW_FRIEND` | reg + send | `hh_friend_list/Friend List Handler Class`, `hh_friend_list/Friend List Interface Class`, `hh_messenger/Draw Friend Class` (+5 more) |
| `FRIENDLIST_ACCEPTFRIEND` | reg + send | `hh_friend_list/Friend List Component Class`, `hh_friend_list/Friend List Handler Class` |
| `FRIENDLIST_DECLINEFRIEND` | reg + send | `hh_friend_list/Friend List Component Class`, `hh_friend_list/Friend List Handler Class` |
| `FRIENDLIST_FRIENDREQUEST` | reg + send | `hh_friend_list/Friend List Component Class`, `hh_friend_list/Friend List Handler Class` |
| `FRIENDLIST_GETFRIENDREQUESTS` | regMsgList | `hh_friend_list/Friend List Handler Class` |
| `FRIENDLIST_GETOFFLINEFRIENDS` | regMsgList | `hh_friend_list/Friend List Handler Class` |
| `FRIENDLIST_INIT` | regMsgList | `hh_friend_list/Friend List Handler Class` |
| `FRIENDLIST_UPDATE` | regMsgList | `hh_friend_list/Friend List Handler Class` |
| `GETAVAILABLEBADGES` | regMsgList | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `GETSELECTEDBADGES` | reg + send | `hh_entry_init/Login Component Class`, `hh_entry_init/Login Handler Class`, `hh_human/Human Class EX` |
| `GETSPACENODEUSERS` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GETUSERCREDITLOG` | regMsgList | `hh_purse/Purse Handler Class` |
| `GET_BUDDY_REQUESTS` | regMsgList | `hh_messenger/Messenger Handler Class` |
| `GET_GROUP_DETAILS` | send() | `hh_room/Group Info Class`, `hh_room_utils/Group Info Class` |
| `GET_IGNORE_LIST` | regMsgList | `hh_registrat/Registration Handler Class` |
| `GET_PROFILE_BACKGROUNDS` | regMsgList | `hh_shared/Hobba Handler Class` |
| `GET_PROFILE_TABLE` | reg + send | `hh_navigator/Navigator Explore Class`, `hh_room/Social Dock Skills Data Class`, `hh_shared/Hobba Handler Class` (+1 more) |
| `GET_USER_PROFILE` | reg + send | `hh_messenger/Messenger Interface Class`, `hh_room/Room Interface Class`, `hh_shared/Hobba Handler Class` |
| `GET_USER_TAGS` | send() | `hh_room_ui/Room Object Displayer Class` |
| `IGNOREUSER` | reg + send | `hh_registrat/Ignore List Class`, `hh_registrat/Registration Handler Class`, `hh_room_utils/Ignore List Class` |
| `KEYSTONE_CLIENT_SURFACE` | reg + send | `hh_entry/Login Handler Class` |
| `KEYSTONE_DECLINE_GAME_INVITE` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_FIND_HABBOS` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_GET_FRIENDS_IN_GAMES` | regMsgList | `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_GET_MUTUAL_FRIENDS` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_GET_RECENT_PLAYERS` | regMsgList | `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_GET_REWIND` | send() | `hh_room/Rewind Manager Class` |
| `KEYSTONE_GET_SOCIAL_FEATURES` | regMsgList | `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_INVITE_TO_GAME` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_PICK_WELCOME_CALL` | send() | `hh_room/Welcome Crew Class` |
| `KEYSTONE_SET_ALLOW_GAME_INVITES` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_SET_AUDIENCE` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_SET_SHOW_MUTUAL_FRIENDS` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `KEYSTONE_SET_WELCOME_CREW` | send() | `hh_room/Welcome Crew Class` |
| `KEYSTONE_WELCOME_BRING_ALONG` | send() | `hh_room/Welcome Crew Class` |
| `LEGACY_DELETE_LOOK` | reg + send | `hh_registrat/My Looks Class` |
| `LEGACY_GET_LOOKS` | reg + send | `hh_registrat/My Looks Class` |
| `LEGACY_SAVE_LOOK` | reg + send | `hh_registrat/My Looks Class` |
| `LETUSERIN` | reg + send | `hh_room/Doorbell Class`, `hh_room/Room Handler Class`, `hh_room_utils/Doorbell Class` |
| `MESSENGERINIT` | regMsgList | `hh_messenger/Messenger Handler Class` |
| `MESSENGER_ACCEPTBUDDY` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_ASSIGNPERSMSG` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_C_CLICK` | reg + send | `hh_messenger/Messenger Handler Class`, `hh_messenger/Messenger Interface Class` |
| `MESSENGER_C_READ` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class`, `hh_messenger/Messenger Interface Class` |
| `MESSENGER_DECLINEBUDDY` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_MARKREAD` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_REQUESTBUDDY` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_SENDMSG` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_SETFAVOURITE` | reg + send | `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `MESSENGER_UPDATE` | reg + send | `hh_messenger/Buddy Massremove Class`, `hh_messenger/Messenger Component Class`, `hh_messenger/Messenger Handler Class` |
| `ORIGINS_IG_ACCEPT_INVITE_REQUEST` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_DECLINE_INVITE_REQUEST` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_INVITE_USER` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_LIST_POSSIBLE_INVITEES` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_SET_USER_TITLE` | regMsgList | `hh_registrat/Registration Handler Class` |
| `REFRESHFIGURE` | regMsgList | `hh_room_terrace/Mountain Handler Class` |
| `RESPECT_USER` | reg + send | `hh_room_utils/Respect Manager Class` |
| `SCR_GET_USER_INFO` | reg + send | `hh_club/Club Handler Class` |
| `SETBADGE` | reg + send | `hh_room/Badge Manager Class`, `hh_room/Room Handler Class`, `hh_room_utils/Badge Manager Class` |
| `SET_PROFILE_BACKGROUND` | reg + send | `hh_shared/Hobba Handler Class`, `hh_shared/Profile Manager Class` |
| `SNOWCUP_ANSWER_INVITE` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_GET_PROFILE` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_INVITE` | reg + send | `hh_ig/IG Handler Class` |
| `STCKR_USER` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `SUSERF` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `UNIGNORE_USER` | reg + send | `hh_registrat/Ignore List Class`, `hh_registrat/Registration Handler Class`, `hh_room_utils/Ignore List Class` |

### Games, Quests, Fishing, Gardening & Events (85)
*Joins/creates/plays BattleBall, SnowStorm, Wobble Squabble, Infobus, Expeditions, Fishing, Gardening, Farming, Derbies, Daily Tasks, and Quests.*

| Packet Name | Source | Used In (Cast / Script) |
| --- | --- | --- |
| `CLAIM_DAILY_TASK` | reg + send | `hh_entry/Login Handler Class`, `hh_interface/Challenge Manager Class` |
| `COOKING_LIST` | reg + send | `hh_cooking/Cooking Handler Class`, `hh_cooking/Cooking Supplier Window Class` |
| `COOKING_OBJECTIVE` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `COOK_BREAKFAST` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `DELETEGAME` | regMsgList | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` |
| `EXP_REQUESTFULLSTATUSUPDATE` | send() | `hh_ig_game_expedition/EXP World Class` |
| `GAMEEVENT` | reg + send | `hh_bbinterface/bb_arena_0 Class`, `hh_bbinterface/bb_arena_1 Class`, `hh_bbinterface/bb_arena_2 Class` (+5 more) |
| `GAMEPARAMETERVALUES` | reg + send | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_gamesys/Gamesystem Messagesender Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` (+1 more) |
| `GAME_BUZZ` | send() | `hh_room/Game Kit Manager Class` |
| `GAME_DICE_PICK` | send() | `hh_room/Game Kit Manager Class` |
| `GAME_RUN_SEEN` | send() | `hh_room/Game Kit Manager Class` |
| `GAME_SIGNAL_SEEN` | send() | `hh_room/Game Kit Manager Class` |
| `GARDENING_COMPOST_PLANT` | reg + send | `hh_farming/Farming Handler Class`, `hh_room/Room Interface Class` |
| `GETINSTANCELIST` | regMsgList | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` |
| `GET_DAILY_TASKS` | regMsgList | `hh_entry/Login Handler Class` |
| `GET_DERBY_LEADERBOARD` | reg + send | `hh_fishing/Fishing Handler Class`, `hh_fishing/Fishing Interface Class` |
| `GET_DERBY_REGISTRATION_STATE` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `GET_FARMING_LEVEL` | regMsgList | `hh_farming/Farming Handler Class` |
| `GET_FARMING_PRODUCTS` | reg + send | `hh_farming/Farming Handler Class`, `hh_farming/Farming Interface Class` |
| `GET_FARMING_STATS` | regMsgList | `hh_farming/Farming Handler Class` |
| `GET_FARMING_TOKENS` | regMsgList | `hh_farming/Farming Handler Class` |
| `GET_FISHING_PRODUCTS` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `GET_FISHING_ROD_LEVEL` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `GET_FISHING_STATS` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `GET_FISHPEDIA_FISHES` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `GET_FISH_TOKENS` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `GET_FRENZY_DERBY_STATE` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `GET_STANDARD_DERBY_STATE` | regMsgList | `hh_fishing/Fishing Handler Class` |
| `INITIATECREATEGAME` | reg + send | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_gamesys/Gamesystem Messagesender Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` (+1 more) |
| `INITIATEJOINGAME` | reg + send | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_gamesys/Gamesystem Messagesender Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` (+1 more) |
| `KITCHEN_BUFFET` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `KITCHEN_COLLECTION` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `KITCHEN_SERVICE` | reg + send | `hh_cooking/Cooking Handler Class`, `hh_room_kitchen/cr_kitchen Class` |
| `LEAVEGAME` | regMsgList | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` |
| `MINIGAME_EVENT` | reg + send | `hh_challenges/Challenges Component Class`, `hh_challenges/Challenges Handler Class` |
| `OBSERVEINSTANCE` | reg + send | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_gamesys/Gamesystem Messagesender Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` (+1 more) |
| `ORIGINS_BUILD_HISTORY_REQUEST` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_IG_CANCEL_GAME` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_CREATE_GAME` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_EXIT_GAME` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_GET_CREATE_GAME_INFO` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_GET_EXPEDITION_JOURNAL` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_GET_GAME_HUB` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_GET_GAME_LIST` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_JOIN_GAME` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_LEAVE_GAME` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_PUBLISH_EXPEDITION_JOURNAL` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_START_GAME` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_START_OBSERVING_GAME` | reg + send | `hh_ig/IG Handler Class` |
| `PLANT_HARVEST` | reg + send | `hh_room/Furniture Plant Class`, `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `PLANT_WATER` | reg + send | `hh_room/Furniture Plant Class`, `hh_room/Furniture Sprinkler Class`, `hh_room/Room Handler Class` (+1 more) |
| `POLL_ANSWER` | reg + send | `hh_poll/Poll Component Class`, `hh_poll/Poll Handler Class` |
| `POLL_CANCEL` | send() | `hh_poll/Poll Component Class` |
| `POLL_EVENT_ELIGIBILITY` | regMsgList | `hh_entry/Login Handler Class` |
| `POLL_REJECT` | reg + send | `hh_poll/Poll Component Class`, `hh_poll/Poll Handler Class` |
| `POLL_START` | reg + send | `hh_poll/Poll Component Class`, `hh_poll/Poll Handler Class` |
| `REJOINGAME` | regMsgList | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` |
| `REQUESTFULLSTATUSUPDATE` | regMsgList | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` |
| `SNOWCUP_ANSWER_OFFER` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_CHECK_IN` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_CREATE_TEAM` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_GET_LIVE` | regMsgList | `hh_ig/IG Handler Class` |
| `SNOWCUP_GET_MATCH` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_GET_REPLAY` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_GET_REPORTS` | regMsgList | `hh_ig/IG Handler Class` |
| `SNOWCUP_GET_STATE` | regMsgList | `hh_ig/IG Handler Class` |
| `SNOWCUP_GET_TEAM` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_PLAY_NOW` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_PROPOSE_TIME` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_REPORT_MATCH` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_RESOLVE_REPORT` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_SET_AVAILABILITY` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_SET_NOTICES` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_SPECTATOR_MUTE` | send() | `hh_ig/IG SnowCup Stands Class` |
| `SNOWCUP_SPECTATOR_SAY` | send() | `hh_ig/IG SnowCup Stands Class` |
| `SNOWCUP_WATCH` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWCUP_WITHDRAW_OFFER` | reg + send | `hh_ig/IG Handler Class` |
| `SNOWSTORM_TEAM_CALL` | send() | `hh_ig_game_snowwar/Snowwar Teamcall Class` |
| `STARTFISHING` | reg + send | `hh_fishing/Fishing Handler Class`, `hh_room/Fish Area Class` |
| `STARTGAME` | regMsgList | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` |
| `SUBMIT_GDPR_REQUEST` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `UNOBSERVEINSTANCE` | regMsgList | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` |
| `VOTE` | reg + send | `hh_room_park/Hubu Handler Class`, `hh_room_park/Hubu Interface Class` |
| `VOTE_PERFORMANCE` | send() | `hh_room_utils/Judge Tool Class` |
| `WATCHGAME` | reg + send | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_gamesys/Gamesystem Messagesender Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` (+1 more) |

### Moderation, Help (CFH) & Misc (153)
*Sends Call For Help (CFH) reports, appeals, room/user moderation actions, and remaining utility/feature packets.*

| Packet Name | Source | Used In (Cast / Script) |
| --- | --- | --- |
| `AC` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `ADCLICK` | send() | `hh_room/Room Interface Class`, `hh_room_pool/FUSE screen Class`, `hh_room_terrace/FUSE screen Class` |
| `APPEAL_CFH` | reg + send | `hh_shared/CFH Report Status Window Class`, `hh_shared/Hobba Handler Class` |
| `BTCKS` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class`, `hh_shared/OLD Ticket Window Manager Class` (+1 more) |
| `CCK` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `CCP` | regMsgList | `hh_cooking/Cooking Handler Class` |
| `CFP` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `CHANGESHRT` | regMsgList | `hh_room_terrace/Mountain Handler Class` |
| `CHANGEWORLD` | reg + send | `hh_room_park/Hubu Handler Class`, `hh_room_park/park_b Class` |
| `CKR` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `CLOSE_CALL` | reg + send | `hh_shared/Hobba Component Class`, `hh_shared/Hobba Handler Class` |
| `CLOSE_UIMAKOPPI` | regMsgList | `hh_room_pool/Pellehyppy Handler Class`, `hh_room_terrace/Mountain Handler Class` |
| `CMG` | regMsgList | `hh_cooking/Cooking Handler Class` |
| `CONSTRUCTION_GET_BOARD` | regMsgList | `hh_construction/Construction Handler Class` |
| `CONSTRUCTION_REPAIR` | reg + send | `hh_construction/Construction Component Class`, `hh_construction/Construction Handler Class` |
| `COPPA_REG_CHECKTIME` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `COPPA_REG_GETREALTIME` | regMsgList | `hh_registrat/Registration Handler Class` |
| `CREATECALLWITHREPORTING` | reg + send | `hh_shared/Hobba Component Class`, `hh_shared/Hobba Handler Class` |
| `CRYFORHELP` | reg + send | `hh_shared/Hobba Component Class`, `hh_shared/Hobba Handler Class` |
| `DAEDALUS_RECUT` | send() | `hh_room/Daedalus Recut Class` |
| `DECLINE_COVER` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `DELETE_PENDING_CALLS_FOR_HELP` | regMsgList | `hh_interface/Dialog Handler Class`, `hh_room_utils/Dialog Handler Class` |
| `DICE_OFF` | reg + send | `hh_room/E-Dice Class`, `hh_room/Furniture Edicehc Class`, `hh_room/Room Handler Class` |
| `FHM` | reg + send | `hh_fishing/Fishing Handler Class`, `hh_fishing/Fishing Interface Class` |
| `FORGET_ME` | reg + send | `hh_entry/Login Component Class`, `hh_entry/Login Handler Class` |
| `GCAP` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue Handler Class` |
| `GCF` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `GCIX` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue Handler Class` |
| `GCS` | regMsgList | `hh_cooking/Cooking Handler Class` |
| `GCS2` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `GDATE` | regMsgList | `hh_shared/Server Date Class` |
| `GETAVAILABLESETS` | regMsgList | `hh_human/Figure System Class`, `hh_shared/Figure System Class`, `hh_shared/OLD Figure System Class` |
| `GETFVRF` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GETINTERST` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class` |
| `GETPARENTCHAIN` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `GET_ACHIEVEMENTS` | regMsgList | `hh_room/Room Handler Class` |
| `GET_ACTIVE_EFFECTS` | regMsgList | `hh_room/Room Handler Class` |
| `GET_ALIAS_LIST` | regMsgList | `hh_dynamic_downloader/Dynamic Downloader Handler Class` |
| `GET_ARTICLE` | reg + send | `hh_bulletin/Bulletin Handler Class`, `hh_bulletin/Bulletin Interface Class` |
| `GET_AVAILABILITY_TIME` | regMsgList | `hh_entry_init/Opening Hours Handler Class` |
| `GET_CFH_CATEGORIES` | regMsgList | `hh_entry/Login Handler Class` |
| `GET_CFH_MY_REPORT_STATUS` | regMsgList | `hh_shared/Hobba Handler Class` |
| `GET_CORE_BALANCES` | regMsgList | `hh_purse/Purse Handler Class` |
| `GET_COVER_QUEUE` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `GET_FACTION_DETAILS` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `GET_HOBBA_ACTIONS` | regMsgList | `hh_shared/Hobba Handler Class` |
| `GET_INFO` | regMsgList | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class` |
| `GET_INSCRIPTIONS` | reg + send | `hh_room/Inscription Picker Class`, `hh_room/Room Handler Class` |
| `GET_MY_SANCTION_STATUS` | regMsgList | `hh_shared/Hobba Handler Class` |
| `GET_NEOPIA_PRODUCTS` | regMsgList | `hh_room_neopia/Neopia Handler Class` |
| `GET_NEOPIA_TOKENS` | regMsgList | `hh_room_neopia/Neopia Handler Class` |
| `GET_PENDING_CALLS_FOR_HELP` | regMsgList | `hh_interface/Dialog Handler Class`, `hh_room_utils/Dialog Handler Class` |
| `GET_PLAY_LIST` | regMsgList | `hh_soundmachine/SoundMachine Handler Class` |
| `GET_POSSIBLE_ACHIEVEMENTS` | regMsgList | `hh_entry_init/Login Handler Class` |
| `GET_TREASURE_MAP_FRAGMENTS` | regMsgList | `hh_room/Room Handler Class` |
| `GFD` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `GOAWAY` | regMsgList | `hh_room/Room Handler Class` |
| `GO_TO_FACTION_HOME` | reg + send | `hh_room/Room Handler Class`, `hh_shared/Profile Manager Class` |
| `GPRC` | reg + send | `hh_cat_code/Catalogue Component Class`, `hh_cat_code/Catalogue Handler Class` |
| `G_HMAP` | regMsgList | `hh_room/Room Handler Class` |
| `G_IDATA` | reg + send | `hh_photo/ORIGINAL Photo Component Class`, `hh_photo/Photo Component Class`, `hh_room/PostIt Manager Class` (+1 more) |
| `G_OBJS` | regMsgList | `hh_room/Room Handler Class` |
| `G_STAT` | regMsgList | `hh_room/Room Handler Class` |
| `G_USRS` | regMsgList | `hh_room/Room Handler Class` |
| `IIM` | reg + send | `hh_games/Games Component Class`, `hh_games/Games Handler Class` |
| `INFORETRIEVE` | regMsgList | `hh_registrat/Registration Handler Class` |
| `ISLAND_WORK` | reg + send | `hh_construction/Construction Handler Class` |
| `JOINPARAMETERVALUES` | reg + send | `hh_gamesys/Gamesystem Messagehandler Class`, `hh_gamesys/Gamesystem Messagesender Class`, `hh_ig_gamesys/Gamesystem Messagehandler Class` (+1 more) |
| `JOIN_FACTION` | reg + send | `hh_room/Group Info Class`, `hh_room/Room Handler Class` |
| `KRAKEN_HARPOON` | send() | `hh_fishing/Kraken Manager Class` |
| `KRAKEN_LAMP` | send() | `hh_fishing/Kraken Manager Class` |
| `KRAKEN_REEL_INPUT` | send() | `hh_fishing/Kraken Reel Class` |
| `KRB` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `KRC` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `KRS` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `LANGCHECK` | reg + send | `hh_entry/Login Handler Class`, `hh_entry_init/Login Handler Class`, `hh_shared/CLangTest` |
| `LEAVE_FACTION` | reg + send | `hh_room/Group Info Class`, `hh_room/Room Handler Class` |
| `LEVELEDITORCOMMAND` | reg + send | `hh_ig_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagesender Class` |
| `MODERATIONACTION` | reg + send | `hh_shared/Hobba Handler Class`, `hh_shared/Hobba Interface Class` |
| `MSG_ACCEPT_TUTOR_INVITATION` | reg + send | `hh_messenger/Messenger Handler Class`, `hh_room_ui/Room Bar Extensions Manager` |
| `MSG_PLAYER_INPUT` | reg + send | `hh_ig_gamesys/Gamesystem Messagehandler Class`, `hh_ig_gamesys/Gamesystem Messagesender Class` |
| `MSG_REJECT_TUTOR_INVITATION` | reg + send | `hh_messenger/Messenger Handler Class`, `hh_room_ui/Room Bar Extensions Manager` |
| `NPC_INTERACTION` | reg + send | `hh_challenges/Challenges Component Class`, `hh_challenges/Challenges Handler Class` |
| `OCH` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `OCJ` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `OCP` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `OCS` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `OCS2` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `OFO` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `OQC` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `ORIGINS_APPLY_BUILD_DRAFT` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_BUILD_DRAFT_QUOTE` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_BUILD_REDO` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_BUILD_REVERT` | reg + send | `hh_room/Build History Class`, `hh_room/Room Handler Class` |
| `ORIGINS_BUILD_UNDO` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_CLIENT_AWAY` | regMsgList | `hh_entry/Login Handler Class` |
| `ORIGINS_CLIENT_BACK` | regMsgList | `hh_entry/Login Handler Class` |
| `ORIGINS_COMPANION_DISMISS` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_COMPANION_SUMMON` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `ORIGINS_GET_AVAILABLE_TITLES` | regMsgList | `hh_registrat/Registration Handler Class` |
| `ORIGINS_GET_OWN_TITLE` | regMsgList | `hh_registrat/Registration Handler Class` |
| `ORIGINS_GET_WRANGLING_STATS` | regMsgList | `hh_room/Room Handler Class` |
| `ORIGINS_IG_CHANGE_PARAMETERS` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_CHECK_DIRECTORY_STATUS` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_GET_LEADERBOARD` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_GET_LEVEL_HALL_OF_FAME` | reg + send | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_PLAYER_INPUT` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_IG_PLAY_AGAIN` | regMsgList | `hh_ig/IG Handler Class` |
| `ORIGINS_SET_BUILD_MODE` | reg + send | `hh_room/Build Assist Class`, `hh_room/Room Handler Class` |
| `PCS` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `PICK_ALL` | reg + send | `hh_room/Room Component Class`, `hh_room/Room Handler Class` |
| `PICK_CRYFORHELP` | reg + send | `hh_shared/Hobba Component Class`, `hh_shared/Hobba Handler Class` |
| `PPI` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `PREP_RUSH` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `PTM` | reg + send | `hh_paalu/Paalu Handler Class`, `hh_paalu/Paalu Interface Class` |
| `PUSH_OPENED` | reg + send | `hh_entry/Push Manager Class` |
| `PUSH_SETTINGS_GET` | regMsgList | `hh_entry/Push Manager Class` |
| `PUSH_SETTINGS_SET` | reg + send | `hh_entry/Push Manager Class` |
| `QUIT` | regMsgList | `hh_room/Room Handler Class` |
| `RECOVERY_CAPABILITY` | reg + send | `hh_entry/Login Component Class`, `hh_entry/Login Handler Class` |
| `RECOVERY_ISSUE` | reg + send | `hh_entry/Login Component Class`, `hh_entry/Login Handler Class` |
| `RECOVERY_RESUME` | reg + send | `hh_entry/Login Component Class`, `hh_entry/Login Handler Class` |
| `RECOVERY_REVOKE` | reg + send | `hh_entry/Login Component Class`, `hh_entry/Login Handler Class` |
| `REDEEM_VOUCHER` | reg + send | `hh_purse/Purse Component Class`, `hh_purse/Purse Handler Class` |
| `REMEMBER_ME` | regMsgList | `hh_entry/Login Handler Class` |
| `RENTABLE_SPACE_RENT` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `RENTABLE_SPACE_UPDATE` | reg + send | `hh_room/Room Handler Class`, `hh_room/Room Interface Class` |
| `REPORT_LATENCY` | reg + send | `hh_entry_init/Login Component Class`, `hh_entry_init/Login Handler Class` |
| `REPORT_UNLAWFUL` | send() | `hh_room/Reporting Manager Class` |
| `SBUSYF` | regMsgList | `hh_navigator/Navigator Handler Class` |
| `SCF` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `SCP` | regMsgList | `hh_cooking/Cooking Handler Class` |
| `SCR` | regMsgList | `hh_cooking/Cooking Handler Class` |
| `SCR2` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `SHARED_PROGRESS_PREFERENCES_GET_V2` | regMsgList | `hh_room/Shared Progress Handler Class` |
| `SIGN` | reg + send | `hh_room_pool/Pellehyppy Component Class`, `hh_room_pool/Pellehyppy Handler Class` |
| `SIGN_IN_METHODS_GET` | regMsgList | `hh_entry/Sign In Methods Class` |
| `SIGN_IN_METHOD_LINK` | regMsgList | `hh_entry/Sign In Methods Class` |
| `SIGN_IN_METHOD_UNLINK` | regMsgList | `hh_entry/Sign In Methods Class` |
| `SOR` | reg + send | `hh_cooking/Cooking Component Class`, `hh_cooking/Cooking Handler Class` |
| `SPIN_WHEEL_OF_FORTUNE` | reg + send | `hh_room/Habbo Wheel Class`, `hh_room/Room Handler Class` |
| `SRCHF` | reg + send | `hh_navigator/Navigator Component Class`, `hh_navigator/Navigator Handler Class` |
| `START_PERFORMANCE` | send() | `hh_room_utils/Performer Song Selector Class` |
| `TEST_LATENCY` | reg + send | `hh_entry_init/Login Component Class`, `hh_entry_init/Login Handler Class` |
| `THROW_DICE` | reg + send | `hh_room/E-Dice Class`, `hh_room/Furniture Bottle Class`, `hh_room/Furniture Edicehc Class` (+1 more) |
| `TRYBUS` | regMsgList | `hh_room_park/Hubu Handler Class` |
| `TUTORIAL_COMPLETED` | reg + send | `hh_entry/Login Handler Class`, `hh_entry/Tutorial System Class`, `hh_room/Room Tutorial Class` |
| `TUTORIAL_TRACK_STEP` | reg + send | `hh_entry/Login Handler Class`, `hh_entry/Tutorial System Class`, `hh_room/Room Tutorial Class` |
| `UNDO_HOBBA_ACTION` | reg + send | `hh_shared/Hobba Handler Class`, `hh_shared/Hobba Interface Class` |
| `UPDATE` | reg + send | `hh_registrat/Registration Component Class`, `hh_registrat/Registration Handler Class` |
| `UPDATEINFOSTAND` | reg + send | `hh_room/Infostand Editor Class`, `hh_room/Room Handler Class` |
| `UPDATE_PLAY_LIST` | reg + send | `hh_soundmachine/SongList Manager Class`, `hh_soundmachine/SoundMachine Handler Class` |
| `XCP` | regMsgList | `hh_cooking/Cooking Handler Class` |

---

## Part 2: All 1,293 Scripts (Grouped by Cast)

Casts are ordered by script count (largest first). Each entry lists the script name, Lingo script type (`movie`, `parent`, `behavior`), handler count, and sample handler names.

### `hh_room` (291 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 729 | `Content Report Script` | movie | 1 | `openContentReport` |
| 730 | `Room Rights API` | movie | 14 | `roomCan`, `roomGrants`, `roomPermissionsKnown`, `mayGiveRoomRoles`, `openRoomRoles`, … (+9) |
| 731 | `Room Interface Class` | parent | 444 | `construct`, `deconstruct`, `setOriginsOnboardingGuidedWalkActive`, `buildCopyTakesClick`, `krakenTakesRoomClick`, … (+439) |
| 732 | `Room Component Class` | parent | 227 | `construct`, `deconstruct`, `prepare`, `updateActiveObjects`, `refreshActiveAnimationThrottle`, … (+222) |
| 733 | `Room Handler Class` | parent | 197 | `construct`, `deconstruct`, `handle_opc_ok`, `handle_clc`, `handle_youaremod`, … (+192) |
| 734 | `Badge Manager Class` | parent | 15 | `construct`, `deconstruct`, `remoteMemberReady`, `openBadgeWindow`, `closeBadgeWindow`, … (+10) |
| 735 | `Room Geometry Class` | parent | 14 | `construct`, `define`, `loadHeightMap`, `getScreenCoordinate`, `getCoordinateHeight`, … (+9) |
| 736 | `Room Hiliter Class` | parent | 5 | `construct`, `deconstruct`, `define`, `update`, `redirectEvent` |
| 737 | `Object Mover Class` | parent | 26 | `construct`, `deconstruct`, `define`, `reloadObjectSprites`, `close`, … (+21) |
| 738 | `Container Hand Class` | parent | 64 | `construct`, `deconstruct`, `getTextWriter`, `trimTextImage`, `hideItemID`, … (+59) |
| 739 | `Safe Trader Class` | parent | 51 | `construct`, `deconstruct`, `startTrade`, `stopObjectMoverStripAddToTrading`, `addObjectMoverStripToTrading`, … (+46) |
| 740 | `Human Class EX` | parent | 175 | `construct`, `deconstruct`, `define`, `changeFigureAndData`, `setup`, … (+170) |
| 741 | `Bodypart Class EX` | parent | 38 | `construct`, `clearGraphics`, `resetMemberCache`, `define`, `setAnimations`, … (+33) |
| 742 | `Bot Object Class` | parent | 5 | `getInfo`, `getPicture`, `wearsSmallOnlyClothes`, `action_taked`, `action_gived` |
| 743 | `Swimmer Class EX` | parent | 15 | `define`, `changeFigureAndData`, `getPelleFigure`, `getFigure`, `isSwimming`, … (+10) |
| 744 | `Swimpart Class EX` | parent | 6 | `define`, `update`, `render`, `defineInk`, `setUnderWater`, … (+1) |
| 745 | `HumanExtra Sign Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `show_sign` |
| 746 | `Active Object Class` | parent | 63 | `construct`, `deconstruct`, `define`, `isFurnitureOcclusionSpriteRenderable`, `getFurnitureOcclusionSprites`, … (+58) |
| 747 | `Passive Object Class` | parent | 22 | `construct`, `deconstruct`, `define`, `prepare`, `getInfo`, … (+17) |
| 748 | `Item Object Class` | parent | 22 | `construct`, `deconstruct`, `define`, `getClass`, `getOwnerName`, … (+17) |
| 749 | `Select Arrow Class` | parent | 8 | `construct`, `deconstruct`, `Init`, `show`, `hide`, … (+3) |
| 750 | `Balloon Manager` | parent | 20 | `construct`, `deconstruct`, `updateLayoutMetrics`, `createballoonImg`, `renderChatText`, … (+15) |
| 751 | `Balloon Class` | parent | 10 | `construct`, `deconstruct`, `isGameRoom`, `defineBalloon`, `UpdateBalloonPos`, … (+5) |
| 752 | `Balloon pulse Class` | parent | 7 | `construct`, `deconstruct`, `definePulse`, `removePulse`, `OpeningBalloon`, … (+2) |
| 753 | `Flood Blocking Class` | parent | 4 | `Init`, `writtenFor`, `deconstruct`, `update` |
| 754 | `User Chooser Class` | parent | 8 | `construct`, `deconstruct`, `closeChooser`, `isGameRoom`, `setMode`, … (+3) |
| 755 | `Pet Class` | parent | 54 | `construct`, `deconstruct`, `define`, `setup`, `update`, … (+49) |
| 756 | `Petpart Class` | parent | 17 | `deconstruct`, `define`, `update`, `render`, `defineDir`, … (+12) |
| 757 | `Ad Manager` | parent | 12 | `construct`, `deconstruct`, `hideAd`, `showAd`, `Init`, … (+7) |
| 758 | `Interstitial Manager` | parent | 16 | `construct`, `deconstruct`, `Init`, `getInterstitialMemNum`, `getInterstitialLink`, … (+11) |
| 759 | `Badge Effect Class` | parent | 4 | `construct`, `deconstruct`, `Init`, `update` |
| 760 | `Furni Chooser Class` | parent | 27 | `construct`, `deconstruct`, `showList`, `close`, `update`, … (+22) |
| 761 | `Furniture Momentary State Class` | parent | 5 | `construct`, `prepare`, `updateStuffdata`, `update`, `showDefaultState` |
| 762 | `Chat History Class` | parent | 50 | `construct`, `deconstruct`, `getItalicWriter`, `getExitWriter`, `getPlainWriter`, … (+45) |
| 763 | `Preview Renderer Class` | parent | 16 | `construct`, `deconstruct`, `hasBodyDye`, `material`, `getPreviewMember`, … (+11) |
| 764 | `Furniture Fireplace Poly Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 765 | `Furniture Bottle Class` | parent | 6 | `prepare`, `diceThrown`, `update`, `roll`, `startRolling`, … (+1) |
| 766 | `Furniture Red TV Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 767 | `E-Dice Class` | parent | 4 | `prepare`, `select`, `diceThrown`, `update` |
| 768 | `Birdie Class` | parent | 7 | `deconstruct`, `prepare`, `updateStuffdata`, `update`, `setOn`, … (+2) |
| 769 | `Furniture Present Class` | parent | 3 | `prepare`, `select`, `showCard` |
| 770 | `Package Card Class` | parent | 9 | `construct`, `deconstruct`, `define`, `showCard`, `hideCard`, … (+4) |
| 771 | `Furniture Holo Class` | parent | 7 | `prepare`, `updateStuffdata`, `update`, `setHoloLight`, `setOn`, … (+2) |
| 772 | `Furniture Fireplace Class` | parent | 4 | `prepare`, `updateStuffdata`, `update`, `select` |
| 773 | `Furniture Fridge Class` | parent | 7 | `prepare`, `updateStuffdata`, `select`, `giveDrink`, `getDrinkname`, … (+2) |
| 774 | `Furniture Wood TV Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 775 | `Furniture Lamp Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 776 | `Furniture Lamp2 Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 777 | `Furniture Candle Class` | parent | 7 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+2) |
| 778 | `Furniture Toilet Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 779 | `Furniture Bath Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 780 | `Furniture Sink Class` | parent | 7 | `prepare`, `updateStuffdata`, `select`, `giveDrink`, `getDrinkname`, … (+2) |
| 781 | `Furniture Luxus TV Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 782 | `Furniture Teleport Class` | parent | 1 | `select` |
| 783 | `Furniture Divider Class` | parent | 7 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+2) |
| 784 | `Furniture Samovar Class` | parent | 4 | `prepare`, `select`, `giveDrink`, `getDrinkname` |
| 785 | `PostIt Item Class` | parent | 2 | `select`, `setColor` |
| 786 | `PostIt Manager Class` | parent | 10 | `construct`, `deconstruct`, `open`, `close`, `delete`, … (+5) |
| 787 | `Furniture Edicehc Class` | parent | 4 | `prepare`, `select`, `diceThrown`, `update` |
| 788 | `Furniture Hcamme Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 789 | `Furniture Rare Globe Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 790 | `Furniture Rare Fountain Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 791 | `Furniture HiveLamp Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 792 | `Furniture Parasol Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 793 | `Furniture Score Class` | parent | 5 | `prepare`, `relocate`, `updateStuffdata`, `setScore`, `select` |
| 794 | `Furniture Hockeylight Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 795 | `Trophy Class` | parent | 2 | `prepare`, `select` |
| 796 | `Plate Class` | parent | 8 | `construct`, `deconstruct`, `hidePlate`, `show`, `showStars`, … (+3) |
| 797 | `Furniture Desk Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 798 | `Watermatic Class` | parent | 3 | `prepare`, `select`, `giveDrink` |
| 799 | `Furniture Food Class` | parent | 2 | `prepare`, `updateStuffdata` |
| 800 | `Furniture Waterbowl Class` | parent | 3 | `prepare`, `updateStuffdata`, `select` |
| 801 | `Pet Toy Class` | parent | 15 | `prepare`, `updateStuffdata`, `updateRuntimeData`, `select`, `thrown`, … (+10) |
| 802 | `Furniture Sprinkler Class` | parent | 8 | `prepare`, `define`, `playLeavesEffect`, `playWaterEffect`, `getInfo`, … (+3) |
| 803 | `Furniture DragonLamp Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 804 | `Furniture Fan Class` | parent | 6 | `prepare`, `updateStuffdata`, `update`, `setOn`, `setOff`, … (+1) |
| 805 | `Furniture IcecreamMachine Class` | parent | 8 | `prepare`, `updateStuffdata`, `update`, `isExecutiveICM`, `switchMember`, … (+3) |
| 806 | `Queue Class` | parent | 4 | `prepare`, `updateStuffdata`, `setAnimation`, `update` |
| 807 | `Queue Public Class` | parent | 4 | `prepare`, `updateStuffdata`, `setAnimation`, `update` |
| 808 | `Furniture Marquee Class` | parent | 7 | `prepare`, `updateStuffdata`, `update`, `switchMember`, `setOn`, … (+2) |
| 809 | `Furniture Scifirocket Class` | parent | 13 | `construct`, `deconstruct`, `prepareForMove`, `prepare`, `createSmokeSprites`, … (+8) |
| 810 | `Furniture Scifidoor Class` | parent | 11 | `construct`, `prepareForMove`, `prepare`, `updateStuffdata`, `update`, … (+6) |
| 811 | `Furniture Scifiport Class` | parent | 7 | `prepare`, `updateStuffdata`, `update`, `updateScifiPort`, `setOn`, … (+2) |
| 812 | `Doorbell Class` | parent | 11 | `construct`, `deconstruct`, `addDoorbellRinger`, `removeRingingUser`, `removeFromList`, … (+6) |
| 813 | `Spectator System Class` | parent | 7 | `construct`, `deconstruct`, `getSpectatorMode`, `setSpectatorMode`, `updateSpectatorCount`, … (+2) |
| 814 | `Shadow Manager` | parent | 7 | `construct`, `deconstruct`, `define`, `addShadow`, `removeShadow`, … (+2) |
| 815 | `Item Object Extension Class` | parent | 17 | `define`, `select`, `update`, `solveMembers`, `updateLocation`, … (+12) |
| 816 | `Active Object Extension Class` | parent | 29 | `deconstruct`, `define`, `prepare`, `select`, `updateWithBudget`, … (+24) |
| 817 | `Furniture PartyBeamer Class` | parent | 4 | `define`, `update`, `getNewPoint`, `getRandomAmplitudeFactor` |
| 818 | `Details Bubble Class` | parent | 8 | `construct`, `deconstruct`, `createWithContent`, `updateBubble`, `destroy`, … (+3) |
| 819 | `Furniture Barrier Class` | parent | 5 | `prepare`, `updateStuffdata`, `setState`, `update`, `select` |
| 820 | `Furniture Traffic Light Class` | parent | 8 | `prepare`, `deconstruct`, `isSignalLight`, `updateStuffdata`, `setState`, … (+3) |
| 821 | `AltCode Control Class` | parent | 3 | `construct`, `deconstruct`, `eventProcAltCodeSelected` |
| 822 | `Change Clothes Effect Class` | parent | 6 | `construct`, `deconstruct`, `removeFromObjectManager`, `defineWithSprite`, `define`, … (+1) |
| 823 | `Window Class` | parent | 3 | `prepareForMove`, `deconstruct`, `updateLocation` |
| 824 | `Furniture OneWayDoor Class` | parent | 2 | `select`, `setDoor` |
| 825 | `OneWayDoor Manager Class` | parent | 4 | `construct`, `deconstruct`, `changeStatus`, `regMessageListener` |
| 826 | `Room Tutorial Class` | parent | 16 | `construct`, `deconstruct`, `isRunning`, `startTutorial`, `showCurrentStep`, … (+11) |
| 827 | `Fish Sign Class` | parent | 2 | `prepare`, `select` |
| 828 | `Fish Area Class` | parent | 14 | `prepare`, `deconstruct`, `update`, `updateMark`, `isMarkWanted`, … (+9) |
| 829 | `HumanExtra FishingRod Class` | parent | 13 | `construct`, `deconstruct`, `animate`, `updateLocZ`, `update`, … (+8) |
| 830 | `Furniture Teleport2 Class` | parent | 10 | `prepare`, `updateStuffdata`, `select`, `tryDoor`, `startTeleport`, … (+5) |
| 831 | `Furniture GardenPlant Class` | parent | 1 | `select` |
| 832 | `Reporting Manager Class` | parent | 39 | `construct`, `deconstruct`, `contentTypes`, `contentSpec`, `specText`, … (+34) |
| 833 | `Group Info Class` | parent | 19 | `construct`, `deconstruct`, `updateGroupInformation`, `getGroupInformation`, `getGroupLogoMemberNum`, … (+14) |
| 834 | `NPC Object Class` | parent | 15 | `deconstruct`, `define`, `update`, `resetValues`, `action_mv`, … (+10) |
| 835 | `Habbo Wheel Class` | parent | 4 | `define`, `select`, `update`, `setState` |
| 836 | `State Change Animated Active Object Extension Class` | parent | 30 | `deconstruct`, `define`, `prepare`, `select`, `updateWithBudget`, … (+25) |
| 837 | `Credit Redeem Confirmation Class` | parent | 7 | `construct`, `deconstruct`, `Init`, `createUiWindow`, `eventProcMouseUp`, … (+2) |
| 838 | `Credit Furni Class` | parent | 5 | `construct`, `deconstruct`, `prepare`, `select`, `showRedeemInterface` |
| 839 | `Crossfade Furni Class` | parent | 4 | `define`, `update`, `setState`, `initBlends` |
| 840 | `FadeAnimation Furni Class` | parent | 4 | `define`, `update`, `setState`, `initBlends` |
| 841 | `Move Blocker Class` | parent | 1 | `select` |
| 842 | `Infostand Editor Class` | parent | 47 | `construct`, `deconstruct`, `closeObject`, `openOrderInfoWindow`, `initAvailableItems`, … (+42) |
| 843 | `Furniture Cooking Station Class` | parent | 7 | `prepare`, `define`, `getInfo`, `setFrame`, `select`, … (+2) |
| 844 | `Furniture Market Stall Class` | parent | 16 | `construct`, `define`, `updateStall`, `deconstruct`, `confirmPickup`, … (+11) |
| 845 | `Furniture Rentable Space Class` | parent | 7 | `prepare`, `deconstruct`, `updateStuffdata`, `updateRoomRentedSpace`, `removeRoomRentedSpace`, … (+2) |
| 846 | `Market Product Preview Class` | parent | 14 | `construct`, `deconstruct`, `define`, `getPicture`, `flipImage`, … (+9) |
| 847 | `Market Manager Class` | parent | 75 | `construct`, `deconstruct`, `openMarketWindow`, `closeMarketWindow`, `updateMarketOffersImg`, … (+70) |
| 848 | `Treasure Map Manager Class` | parent | 42 | `construct`, `deconstruct`, `clearTempData`, `objectClicked`, `closeAllWindows`, … (+37) |
| 849 | `Market History Manager Class` | parent | 4 | `construct`, `deconstruct`, `showHistory`, `closeHistory` |
| 850 | `Market History Window Class` | parent | 32 | `construct`, `deconstruct`, `openWithHistory`, `closeWindow`, `setStaticText`, … (+27) |
| 851 | `Furniture Fishing Hole Class` | parent | 5 | `prepare`, `updateStuffdata`, `select`, `giveDrink`, `openCloseDoor` |
| 852 | `Furniture Plant Class` | parent | 15 | `prepare`, `define`, `getInfo`, `getCustom`, `setForecast`, … (+10) |
| 853 | `Leaves Effect Class` | parent | 7 | `construct`, `deconstruct`, `initLeaves`, `start`, `removeFromObjectManager`, … (+2) |
| 854 | `Water Effect Class` | parent | 5 | `construct`, `deconstruct`, `start`, `removeFromObjectManager`, `update` |
| 855 | `Plant Sack Furni Class` | parent | 5 | `construct`, `deconstruct`, `prepare`, `select`, `showConfirmationInterface` |
| 856 | `Plant Sack Redeem Confirmation Class` | parent | 6 | `construct`, `deconstruct`, `Init`, `createUiWindow`, `eventProcMouseUp`, … (+1) |
| 857 | `Furniture Counter Clock Class` | parent | 10 | `construct`, `prepare`, `relocate`, `updateStuffdata`, `readSeconds`, … (+5) |
| 858 | `Furniture Hockey Score Class` | parent | 3 | `construct`, `select`, `layerHit` |
| 859 | `Furniture Noticeboard Class` | parent | 1 | `select` |
| 860 | `Origins Onboarding Furniture Target Overlay Class` | parent | 9 | `construct`, `deconstruct`, `define`, `update`, `cacheHiliterMember`, … (+4) |
| 861 | `Sora Task Window Manager Class` | parent | 44 | `construct`, `deconstruct`, `setEligibility`, `trackTask`, `isPlacingTask`, … (+39) |
| 862 | `Backpack Manager Class` | parent | 57 | `construct`, `renderButtons`, `buttonWidth`, `asking`, `shownButtons`, … (+52) |
| 863 | `Status Effect Manager Class` | parent | 24 | `construct`, `deconstruct`, `remoteMemberReady`, `constructTimeout`, `deconstructTimeout`, … (+19) |
| 864 | `HumanExtra Effect Animation Class` | parent | 9 | `construct`, `deconstruct`, `define`, `Refresh`, `setLocation`, … (+4) |
| 865 | `HumanExtra FightCloud Animation Class` | parent | 9 | `construct`, `deconstruct`, `define`, `Refresh`, `setLocation`, … (+4) |
| 866 | `HumanExtra Score Effect Animation Class` | parent | 10 | `construct`, `deconstruct`, `define`, `Refresh`, `setLocation`, … (+5) |
| 867 | `Balloon Furni Class` | parent | 5 | `construct`, `deconstruct`, `update`, `select`, `showPopInterface` |
| 868 | `Balloon Pop Confirmation Class` | parent | 9 | `construct`, `deconstruct`, `Init`, `updateTarget`, `createUiWindow`, … (+4) |
| 869 | `Blueprint Manager Class` | parent | 152 | `construct`, `deconstruct`, `getWindowObject`, `getLibrary`, `getSelectedBlueprintID`, … (+147) |
| 870 | `Blueprint Placement Overlay Class` | parent | 36 | `construct`, `deconstruct`, `begin`, `setTransform`, `setAnchor`, … (+31) |
| 871 | `Blueprint Preview Renderer Class` | parent | 27 | `construct`, `deconstruct`, `renderBlueprint`, `getBlueprintVisualStateSignature`, `renderBlueprintFloor`, … (+22) |
| 872 | `Blueprint Selection Overlay Class` | parent | 12 | `construct`, `deconstruct`, `begin`, `setAnchor`, `update`, … (+7) |
| 873 | `Blueprint Studio Window Class` | parent | 44 | `construct`, `deconstruct`, `open`, `close`, `showMyView`, … (+39) |
| 874 | `Blueprint Workflow Window Class` | parent | 58 | `construct`, `deconstruct`, `openPlacement`, `openCapture`, `closeWorkflow`, … (+53) |
| 875 | `Bulk Furniture Mover Class` | parent | 21 | `construct`, `deconstruct`, `begin`, `update`, `movePreviewTo`, … (+16) |
| 876 | `Bulk Furniture Selection Overlay Class` | parent | 15 | `construct`, `deconstruct`, `begin`, `setAnchor`, `getBounds`, … (+10) |
| 877 | `Room Competition Manager Class` | parent | 30 | `construct`, `deconstruct`, `getRoomInterface`, `openRoomCompetition`, `requestCompetitionList`, … (+25) |
| 878 | `Room Competition Interface Class` | parent | 130 | `construct`, `deconstruct`, `getComponent`, `getRoomCompetitionManager`, `getRoomCompetitionCapture`, … (+125) |
| 879 | `Reward Track Class` | parent | 138 | `construct`, `deconstruct`, `rewardTracksReceived`, `rewardTrackProgressReceived`, `clearGuidanceForCompletedAction`, … (+133) |
| 880 | `Reward Track Premium Confirmation Class` | parent | 24 | `construct`, `deconstruct`, `removeFromObjectManager`, `showConfirmation`, `openWindow`, … (+19) |
| 881 | `Reward Track Feedback Class` | parent | 4 | `construct`, `deconstruct`, `showFeedback`, `rewardsChanged` |
| 882 | `Npc Quest Browser Class` | parent | 24 | `construct`, `deconstruct`, `getManager`, `open`, `position`, … (+19) |
| 883 | `Npc Quest Bubble Renderer Class` | parent | 20 | `construct`, `deconstruct`, `measureWidth`, `wrapLines`, `joinLines`, … (+15) |
| 884 | `Npc Quest Conversation Class` | parent | 41 | `construct`, `deconstruct`, `getManager`, `getRenderer`, `getPresentation`, … (+36) |
| 885 | `Npc Quest Handler Class` | parent | 15 | `construct`, `deconstruct`, `getManager`, `regMsgList`, `readCount`, … (+10) |
| 886 | `Npc Quest Interface Class` | parent | 17 | `construct`, `deconstruct`, `getManager`, `getBrowser`, `showLoading`, … (+12) |
| 887 | `Npc Quest Manager Class` | parent | 58 | `construct`, `deconstruct`, `getInterface`, `login`, `hello`, … (+53) |
| 888 | `Shared Progress Handler Class` | parent | 5 | `construct`, `deconstruct`, `regMsgList`, `request`, `handlePreferences` |
| 889 | `Shared Progress Manager Class` | parent | 79 | `construct`, `deconstruct`, `login`, `disconnect`, `roomReady`, … (+74) |
| 890 | `Shared Progress Window Class` | parent | 46 | `construct`, `deconstruct`, `getManager`, `getChrome`, `stackWidth`, … (+41) |
| 891 | `Furniture StudyDesk Class` | parent | 6 | `prepare`, `updateStuffdata`, `setState`, `select`, `switchMember`, … (+1) |
| 892 | `Dock Chrome Class` | parent | 74 | `construct`, `deconstruct`, `colour`, `setNight`, `isNight`, … (+69) |
| 893 | `Dock Chat Class` | parent | 237 | `construct`, `deconstruct`, `newTabs`, `logTabs`, `speakerTabs`, … (+232) |
| 894 | `Dock Highlight Class` | parent | 14 | `construct`, `deconstruct`, `memberNames`, `target`, `show`, … (+9) |
| 895 | `Dock HabMoji Class` | parent | 33 | `construct`, `deconstruct`, `glyphTable`, `getWindowID`, `getChrome`, … (+28) |
| 896 | `Dock Furni Class` | parent | 66 | `construct`, `deconstruct`, `getChrome`, `roomMessages`, `roomChanged`, … (+61) |
| 897 | `Furni Rows Class` | parent | 5 | `rows`, `total`, `entry`, `isSandboxFurniID`, `matches` |
| 898 | `Dock Quests Class` | parent | 75 | `construct`, `deconstruct`, `getManager`, `getChrome`, `getPopout`, … (+70) |
| 899 | `Dock Popout Class` | parent | 46 | `construct`, `deconstruct`, `register`, `unregister`, `windowID`, … (+41) |
| 900 | `Writable Book Markup Class` | parent | 11 | `construct`, `styleBit`, `tagBit`, `parse`, `serialize`, … (+6) |
| 901 | `Writable Book Class` | parent | 64 | `construct`, `deconstruct`, `registerMessages`, `resetState`, `send`, … (+59) |
| 902 | `Furniture Writable Book Class` | parent | 1 | `select` |
| 903 | `Expedition Plant State Class` | parent | 1 | `prepare` |
| 904 | `Room Model Class` | parent | 36 | `construct`, `deconstruct`, `getFrame`, `define`, `getScale`, … (+31) |
| 905 | `Room Model Layout Class` | parent | 22 | `construct`, `deconstruct`, `getPartNames`, `patternID`, `decodePattern`, … (+17) |
| 906 | `Room Model Creator Class` | parent | 58 | `construct`, `deconstruct`, `openBuilder`, `showBuilder`, `stopStroke`, … (+53) |
| 907 | `Room Model Creator Bars Class` | parent | 9 | `construct`, `deconstruct`, `show`, `updateDockVisibility`, `registerEvents`, … (+4) |
| 908 | `Dock Visibility Class` | parent | 14 | `construct`, `deconstruct`, `isHidden`, `toggle`, `attach`, … (+9) |
| 909 | `Game Kit Manager Class` | parent | 99 | `construct`, `deconstruct`, `registerMessages`, `roomLeft`, `send`, … (+94) |
| 910 | `Furniture Game Seat Class` | parent | 7 | `define`, `prepare`, `deconstruct`, `updateStuffdata`, `solveMembers`, … (+2) |
| 911 | `Game Kit Buzz Panel Class` | parent | 11 | `construct`, `deconstruct`, `open`, `showSignal`, `hasBuzzed`, … (+6) |
| 912 | `Furniture Game Stop Class` | parent | 14 | `define`, `prepare`, `deconstruct`, `getKind`, `updateStuffdata`, … (+9) |
| 913 | `Game Kit Stop Panel Class` | parent | 13 | `construct`, `deconstruct`, `open`, `place`, `isFor`, … (+8) |
| 914 | `Welcome Crew Class` | parent | 27 | `construct`, `deconstruct`, `registerMessages`, `send`, `getStatus`, … (+22) |
| 915 | `Welcome Crew Calls Class` | parent | 19 | `construct`, `deconstruct`, `getCrew`, `callsChanged`, `showAlert`, … (+14) |
| 916 | `Welcome Crew Personal Class` | parent | 10 | `construct`, `deconstruct`, `offer`, `openWaiting`, `canOpen`, … (+5) |
| 917 | `Furniture Storage Terminal Class` | parent | 1 | `select` |
| 918 | `Storage System Class` | parent | 116 | `construct`, `deconstruct`, `registerMessages`, `send`, `uiText`, … (+111) |
| 919 | `Custom Book Design Class` | parent | 11 | `getShapes`, `getColours`, `getMetals`, `getStrapColours`, `getFields`, … (+6) |
| 920 | `Furniture Custom Book Class` | parent | 7 | `prepare`, `updateStuffdata`, `solveMembers`, `getInfo`, `getDesign`, … (+2) |
| 921 | `Build Assist Class` | parent | 196 | `construct`, `deconstruct`, `canSetExactHeight`, `rolesOff`, `rightsChanged`, … (+191) |
| 922 | `Build History Class` | parent | 13 | `construct`, `deconstruct`, `open`, `close`, `requestRows`, … (+8) |
| 923 | `Build Bar Class` | parent | 53 | `construct`, `deconstruct`, `assist`, `chrome`, `stageHeight`, … (+48) |
| 924 | `Game Kit Help Class` | parent | 8 | `construct`, `deconstruct`, `kinds`, `open`, `getKind`, … (+3) |
| 925 | `Game Kit Zones Class` | parent | 15 | `construct`, `deconstruct`, `show`, `update`, `selectedLight`, … (+10) |
| 926 | `Furniture Game Dice Class` | parent | 8 | `define`, `prepare`, `deconstruct`, `updateStuffdata`, `solveMembers`, … (+3) |
| 927 | `Game Kit Dice Panel Class` | parent | 11 | `construct`, `deconstruct`, `open`, `place`, `isFor`, … (+6) |
| 928 | `Friends Chat Class` | parent | 62 | `construct`, `deconstruct`, `registerMessages`, `send`, `command`, … (+57) |
| 929 | `Dock Friends Class` | parent | 81 | `construct`, `deconstruct`, `getModel`, `getChrome`, `elementIDs`, … (+76) |
| 930 | `Say Typing Class` | parent | 7 | `construct`, `deconstruct`, `keyDown`, `update`, `inRoom`, … (+2) |
| 931 | `Room Competition Capture Class` | parent | 16 | `construct`, `deconstruct`, `getInterface`, `getManager`, `isActive`, … (+11) |
| 932 | `Statue Renderer Class` | parent | 25 | `construct`, `deconstruct`, `tones`, `getDefaultDesign`, `parse`, … (+20) |
| 933 | `Furniture Statue Class` | parent | 7 | `prepare`, `updateStuffdata`, `solveMembers`, `getInfo`, `getDesign`, … (+2) |
| 934 | `Game Kit Simon Panel Class` | parent | 8 | `construct`, `deconstruct`, `open`, `place`, `show`, … (+3) |
| 935 | `Starlight Show Manager Class` | parent | 21 | `construct`, `deconstruct`, `registerMessages`, `roomLeft`, `handleShow`, … (+16) |
| 936 | `Starlight Fireworks Class` | parent | 19 | `construct`, `deconstruct`, `start`, `initFlashes`, `stop`, … (+14) |
| 937 | `Starlight Show Score Class` | parent | 7 | `showId`, `countdownShowId`, `durationMs`, `shellKinds`, `palettes`, … (+2) |
| 938 | `Starlight Drones Class` | parent | 35 | `construct`, `deconstruct`, `start`, `stop`, `setYear`, … (+30) |
| 939 | `Starlight Drone Formations Class` | parent | 4 | `formations`, `cues`, `heads`, `stories` |
| 940 | `Starlight Beams Class` | parent | 10 | `construct`, `deconstruct`, `start`, `stop`, `roomSprite`, … (+5) |
| 941 | `Starlight Facade Class` | parent | 7 | `construct`, `deconstruct`, `start`, `stop`, `roomSprite`, … (+2) |
| 942 | `Starlight Facade Data Class` | parent | 3 | `panes`, `shapeCount`, `levelCount` |
| 943 | `Starlight Water Class` | parent | 18 | `construct`, `deconstruct`, `start`, `floatTiles`, `loadMembers`, … (+13) |
| 944 | `Starlight Stars Class` | parent | 9 | `construct`, `deconstruct`, `start`, `stop`, `drawStars`, … (+4) |
| 945 | `Starlight Atmosphere Cues Class` | parent | 15 | `colors`, `beamColors`, `beamLevels`, `lightEmitters`, `laserEmitters`, … (+10) |
| 946 | `Starlight Wall Class` | parent | 11 | `construct`, `deconstruct`, `start`, `stop`, `update`, … (+6) |
| 947 | `Starlight Wall Data Class` | parent | 12 | `faces`, `pan`, `size`, `regions`, `wash`, … (+7) |
| 948 | `Starlight Asset Sheets Class` | parent | 6 | `album`, `firstShowDay`, `lastShowDay`, `prefetchFromDay`, `sheets`, … (+1) |
| 949 | `Starlight Assets Class` | parent | 4 | `construct`, `prefetch`, `inSeason`, `ensure` |
| 950 | `Blizzard Manager Class` | parent | 43 | `construct`, `deconstruct`, `registerMessages`, `roomLeft`, `clearMoments`, … (+38) |
| 951 | `Blizzard Snow Class` | parent | 6 | `construct`, `deconstruct`, `start`, `stop`, `reserve`, … (+1) |
| 952 | `Blizzard Snowball Class` | parent | 19 | `construct`, `deconstruct`, `start`, `startFromSnowman`, `snowmanHand`, … (+14) |
| 953 | `Market Stall Art Class` | parent | 14 | `construct`, `deconstruct`, `setClient`, `forget`, `furniIcon`, … (+9) |
| 954 | `Daedalus Recut Class` | parent | 37 | `construct`, `deconstruct`, `registerMessages`, `open`, `close`, … (+32) |
| 955 | `Furniture Freeze Class` | parent | 18 | `construct`, `baseClass`, `prepare`, `updateStuffdata`, `applyStuffdata`, … (+13) |
| 956 | `Christmas Calendar Class` | parent | 84 | `construct`, `deconstruct`, `registerMessages`, `send`, `text`, … (+79) |
| 957 | `Festive Manager Class` | parent | 16 | `construct`, `deconstruct`, `registerMessages`, `roomLeft`, `handleSnowman`, … (+11) |
| 958 | `Festive Volley Class` | parent | 10 | `construct`, `deconstruct`, `start`, `stop`, `update`, … (+5) |
| 959 | `Creative Walk Class` | parent | 11 | `construct`, `deconstruct`, `getState`, `walkEvent`, `isEligible`, … (+6) |
| 960 | `Room Invite Picker Class` | parent | 23 | `construct`, `deconstruct`, `getMessenger`, `canInvite`, `isOpen`, … (+18) |
| 961 | `Npc Quest Stage Reveal Class` | parent | 37 | `construct`, `deconstruct`, `isRunning`, `prepare`, `begin`, … (+32) |
| 962 | `Say Reach Class` | parent | 27 | `construct`, `deconstruct`, `holdMs`, `fadeMs`, `peakBlend`, … (+22) |
| 963 | `Rewind Manager Class` | parent | 18 | `construct`, `deconstruct`, `registerMessages`, `isSupported`, `isAvailable`, … (+13) |
| 964 | `Quest Trader Class` | parent | 37 | `construct`, `deconstruct`, `registerMessages`, `open`, `close`, … (+32) |
| 965 | `Furniture Combination Teleport Class` | parent | 2 | `select`, `ensureCombinationLock` |
| 966 | `Combination Lock Class` | parent | 37 | `construct`, `deconstruct`, `registerMessages`, `sendCmd`, `open`, … (+32) |
| 967 | `Island Trader Class` | parent | 9 | `construct`, `deconstruct`, `close`, `showOffers`, `eventProcIsland`, … (+4) |
| 968 | `Inscription Picker Class` | parent | 27 | `construct`, `deconstruct`, `close`, `layoutFor`, `request`, … (+22) |
| 969 | `Furniture Finishes Class` | parent | 57 | `construct`, `leave`, `deconstruct`, `close`, `changed`, … (+52) |
| 970 | `Finish Studio Class` | parent | 48 | `construct`, `close`, `show`, `paper`, `feed`, … (+43) |
| 971 | `Furniture Gumball Pit Class` | parent | 23 | `construct`, `deconstruct`, `define`, `setState`, `solveMembers`, … (+18) |
| 972 | `Room Roles Manager Class` | parent | 44 | `construct`, `deconstruct`, `forgetHolders`, `getRoles`, `rolesKnown`, … (+39) |
| 973 | `Room Roles List Class` | parent | 13 | `construct`, `define`, `fillBehindBar`, `getRows`, `getSelected`, … (+8) |
| 974 | `Room Roles Window Class` | parent | 34 | `construct`, `deconstruct`, `nightChanged`, `getStore`, `open`, … (+29) |
| 975 | `My Roles Window Class` | parent | 39 | `construct`, `deconstruct`, `nightChanged`, `getStore`, `permissions`, … (+34) |
| 976 | `Copy Roles Window Class` | parent | 22 | `construct`, `deconstruct`, `nightChanged`, `getStore`, `open`, … (+17) |
| 977 | `Whisper To Class` | parent | 14 | `construct`, `deconstruct`, `roomLeft`, `modeChanged`, `update`, … (+9) |
| 978 | `Get One Class` | parent | 32 | `construct`, `deconstruct`, `writer`, `art`, `roomLeft`, … (+27) |
| 979 | `Holofriend Renderer Class` | parent | 30 | `construct`, `deconstruct`, `palette`, `getSwatches`, `roomLeft`, … (+25) |
| 980 | `Furniture Holofriend Class` | parent | 14 | `prepare`, `updateStuffdata`, `solveMembers`, `getHolofriendRenderer`, `getArtClass`, … (+9) |
| 981 | `Goal Notes Class` | parent | 67 | `construct`, `deconstruct`, `reset`, `close`, `getChrome`, … (+62) |
| 982 | `Social Dock Class` | parent | 112 | `construct`, `deconstruct`, `forget`, `usesDock`, `getDraw`, … (+107) |
| 983 | `Social Dock Draw Class` | parent | 68 | `construct`, `dayColours`, `nightColours`, `deconstruct`, `isDark`, … (+63) |
| 984 | `Social Dock You Class` | parent | 47 | `construct`, `deconstruct`, `attach`, `opened`, `closed`, … (+42) |
| 985 | `Social Dock Skills Class` | parent | 25 | `construct`, `deconstruct`, `attach`, `opened`, `closed`, … (+20) |
| 986 | `Social Dock Together Class` | parent | 112 | `construct`, `deconstruct`, `followed`, `attach`, `opened`, … (+107) |
| 987 | `Social Dock Played Class` | parent | 37 | `construct`, `deconstruct`, `attach`, `opened`, `getTogether`, … (+32) |
| 988 | `Social Dock Skills Page Class` | parent | 34 | `construct`, `deconstruct`, `attach`, `liveWords`, `skillName`, … (+29) |
| 989 | `Social Dock Skills Data Class` | parent | 50 | `construct`, `deconstruct`, `attach`, `forget`, `changed`, … (+45) |
| 990 | `Social Dock Invite Page Class` | parent | 20 | `construct`, `deconstruct`, `attach`, `opened`, `closed`, … (+15) |
| 991 | `Social Dock Cards Class` | parent | 28 | `construct`, `deconstruct`, `attach`, `opened`, `fill`, … (+23) |
| 992 | `Room Dock Cards Class` | parent | 58 | `construct`, `deconstruct`, `usesCards`, `createPanels`, `panelID`, … (+53) |
| 993 | `Room Dock Look Class` | parent | 53 | `construct`, `deconstruct`, `setDark`, `isDark`, `isCard`, … (+48) |
| 994 | `Room Dock Panel Class` | parent | 116 | `construct`, `deconstruct`, `getChrome`, `getLook`, `getCards`, … (+111) |
| 995 | `Room Dock Room Class` | parent | 33 | `construct`, `deconstruct`, `setKind`, `minSize`, `syncPopoutMin`, … (+28) |
| 996 | `Room Dock Furni Class` | parent | 30 | `construct`, `getPanel`, `dropTicks`, `hasNone`, `whyNot`, … (+25) |
| 997 | `Room Dock Arrivals Class` | parent | 26 | `construct`, `openWindow`, `getChrome`, `getCards`, `stackWidth`, … (+21) |
| 998 | `Room Dock Notes Class` | parent | 16 | `construct`, `openWindow`, `tuck`, `footShows`, `gap`, … (+11) |
| 999 | `Room Dock Goals Class` | parent | 12 | `render`, `hidesNotes`, `pileItems`, `isChatOpen`, `listSpot`, … (+7) |
| 1000 | `Social Dock Head Class` | parent | 26 | `construct`, `deconstruct`, `forget`, `isOn`, `roomReady`, … (+21) |
| 1001 | `Social Dock Night Class` | parent | 3 | `construct`, `habmojiGlyph`, `deconstruct` |
| 1002 | `Explore Scene Class` | parent | 22 | `construct`, `deconstruct`, `start`, `stop`, `forget`, … (+17) |
| 1003 | `Npc Quest Complete Class` | parent | 17 | `construct`, `deconstruct`, `forget`, `getManager`, `questCompleted`, … (+12) |
| 1004 | `Pet Pose Class` | parent | 12 | `construct`, `deconstruct`, `pose`, `hasPose`, `poseImage`, … (+7) |
| 1005 | `Pet Wishes Class` | parent | 47 | `construct`, `deconstruct`, `forgetRoom`, `wishArrived`, `trickDone`, … (+42) |
| 1006 | `Pet Tricks Tray Class` | parent | 44 | `construct`, `deconstruct`, `sparklesID`, `room`, `chrome`, … (+39) |
| 1007 | `Pet Stand Card Class` | parent | 12 | `construct`, `deconstruct`, `isReady`, `inset`, `panel`, … (+7) |
| 1008 | `Celebration Window Class` | parent | 6 | `celebrationID`, `openCelebration`, `celebrate`, `drawSparkles`, `bitmapNamed`, … (+1) |
| 1009 | `Pet Moment Class` | parent | 40 | `construct`, `deconstruct`, `roomLeft`, `forget`, `progressSeen`, … (+35) |
| 1010 | `Pet Play Panel Class` | parent | 115 | `construct`, `deconstruct`, `forget`, `room`, `chrome`, … (+110) |
| 1011 | `Pet Profile Class` | parent | 28 | `construct`, `deconstruct`, `panel`, `room`, `isFor`, … (+23) |
| 1012 | `Stray Meeting Class` | parent | 14 | `construct`, `deconstruct`, `forget`, `cardFor`, `strayNamedIn`, … (+9) |
| 1013 | `Wrangling XP Class` | parent | 10 | `construct`, `deconstruct`, `forget`, `drop`, `hush`, … (+5) |
| 1014 | `Pet Food Page Class` | parent | 13 | `construct`, `bowls`, `foodsFor`, `cooks`, `tiles`, … (+8) |
| 1015 | `Pet Trick Skill Class` | parent | 7 | `construct`, `deconstruct`, `forgetRoom`, `skillsArrived`, `skillFor`, … (+2) |
| 1016 | `Pet Feel Class` | parent | 26 | `construct`, `deconstruct`, `forget`, `forgetRoom`, `gone`, … (+21) |
| 1017 | `Pet Send Class` | parent | 37 | `construct`, `deconstruct`, `forget`, `forgetRoom`, `room`, … (+32) |
| 1018 | `Pet Glitter Class` | parent | 25 | `construct`, `deconstruct`, `forget`, `forgetRoom`, `room`, … (+20) |
| 1019 | `Pet Fetch Class` | parent | 15 | `construct`, `deconstruct`, `forgetRoom`, `room`, `moved`, … (+10) |

### `hh_ig` (119 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 366 | `IG Handler Class` | parent | 108 | `construct`, `deconstruct`, `send_CHECK_DIRECTORY_STATUS`, `send_ROOM_GAME_STATUS`, `send_PLAY_AGAIN`, … (+103) |
| 367 | `IG Component Class` | parent | 18 | `construct`, `deconstruct`, `setActiveIGComponent`, `getActiveIGComponent`, `getActiveIGComponentId`, … (+13) |
| 368 | `IG Interface Class` | parent | 37 | `construct`, `deconstruct`, `toggleWindow`, `showWindow`, `showGamePage`, … (+32) |
| 369 | `IG TooltipManager Class` | parent | 6 | `construct`, `deconstruct`, `handleEvent`, `getTooltipText`, `createTooltipWindow`, … (+1) |
| 370 | `IGComponent Base Class` | parent | 30 | `construct`, `deconstruct`, `Initialize`, `setActiveFlag`, `getActiveFlag`, … (+25) |
| 371 | `IG ListContainer Base Class` | parent | 11 | `construct`, `deconstruct`, `storeNewList`, `updateEntry`, `getListEntry`, … (+6) |
| 372 | `IG ItemContainer Base Class` | parent | 13 | `construct`, `deconstruct`, `define`, `Refresh`, `getProperty`, … (+8) |
| 373 | `IGComponentUI Base Class` | parent | 30 | `construct`, `deconstruct`, `define`, `displayEvent`, `removeWindows`, … (+25) |
| 374 | `IGComponentUI Subcomponent Class` | parent | 21 | `construct`, `deconstruct`, `setID`, `addWindows`, `render`, … (+16) |
| 375 | `IG RoomLoader Class` | parent | 7 | `construct`, `deconstruct`, `constructArena`, `exitArena`, `roomConnected`, … (+2) |
| 376 | `IG GameAssetImport Class` | parent | 24 | `construct`, `deconstruct`, `leaveRoom`, `update`, `startCastDownload`, … (+19) |
| 377 | `IG Recommended Class` | parent | 3 | `construct`, `Initialize`, `pollContentUpdate` |
| 378 | `IG RecommendedUI Class` | parent | 14 | `construct`, `deconstruct`, `renderSubComponents`, `handleUpdate`, `hide`, … (+9) |
| 379 | `IG Popup Class` | parent | 5 | `construct`, `deconstruct`, `Init`, `show`, `hide` |
| 380 | `IG HumanIcon Class` | parent | 7 | `construct`, `deconstruct`, `show_ig_icon`, `hide`, `Refresh`, … (+2) |
| 381 | `IG Backgammon GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 382 | `IG GameTypes Class` | parent | 7 | `construct`, `deconstruct`, `getGameTypeCount`, `convertGamePropsForCreate`, `getAction`, … (+2) |
| 383 | `IG Snowwar GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 384 | `IG BB GameType Class` | parent | 8 | `getAction`, `setCreateProperty`, `getCreateDefaults`, `getIconImage`, `getCastList`, … (+3) |
| 385 | `IG GameList Class` | parent | 39 | `construct`, `deconstruct`, `Initialize`, `openCountOf`, `storeGameInstance`, … (+34) |
| 386 | `IG GameInstanceData Class` | parent | 30 | `construct`, `deconstruct`, `Refresh`, `addUserToGame`, `removeUserFromGame`, … (+25) |
| 387 | `IG GameListUI Class` | parent | 10 | `construct`, `deconstruct`, `getGameTypeHandlerClass`, `getSubComponent`, `getOwnPlayerName`, … (+5) |
| 388 | `IG GameListUI List Class` | parent | 15 | `construct`, `deconstruct`, `addWindows`, `render`, `getGameTypeFilter`, … (+10) |
| 389 | `IG GameListUI Details Class` | parent | 12 | `render`, `getJournal`, `renderJournal`, `eventProcMouseDown`, `renderIntro`, … (+7) |
| 390 | `IG GameListUI Snowwar Class` | parent | 2 | `render`, `renderDuration` |
| 391 | `IG GameListUI BB Class` | parent | 3 | `render`, `renderBBPowerups`, `eventProcMouseHover` |
| 392 | `IG GameListUI Highscore Class` | parent | 4 | `addWindows`, `render`, `renderProperty`, `renderType` |
| 393 | `IG LevelList Class` | parent | 17 | `construct`, `deconstruct`, `Initialize`, `storeLevelListInfo`, `setGameTypeFilter`, … (+12) |
| 394 | `IG LevelInstanceData Class` | parent | 3 | `getLevelHighscore`, `getLevelTeamHighscore`, `requestHallOfFame` |
| 395 | `IG LevelListUI Class` | parent | 7 | `construct`, `deconstruct`, `renderProperty`, `getGameTypeHandlerClass`, `getSubComponent`, … (+2) |
| 396 | `IG LevelListUI List Class` | parent | 11 | `construct`, `deconstruct`, `addWindows`, `render`, `getIdFromPoint`, … (+6) |
| 397 | `IG LevelListUI Details Class` | parent | 12 | `addWindows`, `render`, `renderProperty`, `renderType`, `renderName`, … (+7) |
| 398 | `IG LevelListUI Snowwar Class` | parent | 4 | `render`, `renderProperty`, `renderDuration`, `eventProcMouseDown` |
| 399 | `IG LevelListUI BB Class` | parent | 5 | `render`, `renderProperty`, `renderBBPowerups`, `eventProcMouseDown`, `eventProcMouseHover` |
| 400 | `IG LevelListUI Highscore Class` | parent | 4 | `addWindows`, `render`, `renderProperty`, `renderType` |
| 401 | `IG Prejoin Class` | parent | 2 | `Initialize`, `handleUpdate` |
| 402 | `IG PrejoinUI Class` | parent | 5 | `construct`, `deconstruct`, `displayEvent`, `render`, `eventProcMouseDown` |
| 403 | `IG GameRulesUI Class` | parent | 8 | `construct`, `deconstruct`, `toggle`, `addWindows`, `update`, … (+3) |
| 404 | `IG BottomBarUI Class` | parent | 8 | `construct`, `deconstruct`, `displayEvent`, `showWatchingBar`, `leaveWatching`, … (+3) |
| 405 | `IG ArenaQueueUI Class` | parent | 7 | `construct`, `deconstruct`, `render`, `showQueue`, `dropTimeout`, … (+2) |
| 406 | `IG GameChat Class` | parent | 3 | `construct`, `deconstruct`, `executeGameChat` |
| 407 | `IG GameData Class` | parent | 10 | `construct`, `deconstruct`, `storeUser`, `userLeftGame`, `clear`, … (+5) |
| 408 | `IG JoinedGame Class` | parent | 2 | `Initialize`, `handleUpdate` |
| 409 | `IG JoinedGameUI Class` | parent | 9 | `construct`, `deconstruct`, `setViewMode`, `getSubComponentClass`, `getOwnPlayerName`, … (+4) |
| 410 | `IG JoinedGameUI Details Class` | parent | 13 | `addWindows`, `render`, `renderProperty`, `renderCanStart`, `renderType`, … (+8) |
| 411 | `IG JoinedGameUI Highscore Class` | parent | 5 | `addWindows`, `render`, `renderProperty`, `renderType`, `renderScores` |
| 412 | `IG JoinedGameUI Minimized Class` | parent | 7 | `addWindows`, `render`, `renderProperty`, `renderType`, `renderName`, … (+2) |
| 413 | `IG JoinedGameUI ChangeTeam Class` | parent | 1 | `render` |
| 414 | `IG TeamUI Subcomponent Class` | parent | 10 | `construct`, `deconstruct`, `setInfoFlag`, `existsFlagObject`, `removeFlagObject`, … (+5) |
| 415 | `IG PreGame Class` | parent | 10 | `construct`, `deconstruct`, `displayEvent`, `getJoinedGame`, `getMsecAtNextState`, … (+5) |
| 416 | `IG PreGameUI Class` | parent | 9 | `construct`, `deconstruct`, `displayPlayer`, `displayPlayerLeft`, `displayProgress`, … (+4) |
| 417 | `IG PreGameUI Countdown Class` | parent | 4 | `deconstruct`, `addWindows`, `render`, `getTimeLeftSec` |
| 418 | `IG PreGameUI ProgressBar Class` | parent | 3 | `addWindows`, `render`, `update` |
| 419 | `IG PreGameUI Teams Class` | parent | 5 | `addWindows`, `update`, `displayPlayer`, `displayPlayerDone`, `displayPlayerLeft` |
| 420 | `IG PreGameUI ShowRulesButton Class` | parent | 1 | `addWindows` |
| 421 | `IG PreGameUI HideRulesButton Class` | parent | 1 | `addWindows` |
| 422 | `IG PreGameUI Rules Class` | parent | 1 | `addWindows` |
| 423 | `IG AfterGame Class` | parent | 24 | `deconstruct`, `Initialize`, `handleUpdate`, `displayEvent`, `isCupMatch`, … (+19) |
| 424 | `IG AfterGameUI Class` | parent | 9 | `construct`, `displayPlayerLeft`, `displayPlayerRejoined`, `displayTimeLeft`, `update`, … (+4) |
| 425 | `IG AfterGameUI Gameover Class` | parent | 3 | `deconstruct`, `addWindows`, `update` |
| 426 | `IG AfterGameUI GameScore Class` | parent | 8 | `addWindows`, `displayPlayerLeft`, `displayPlayerRejoined`, `setPlayerFlags`, `setTeamFlags`, … (+3) |
| 427 | `IG AfterGameUI ReplayQuery Class` | parent | 3 | `addWindows`, `render`, `renderCupReturn` |
| 428 | `IG AfterGameUI HighscoreButton Class` | parent | 2 | `addWindows`, `render` |
| 429 | `IG AfterGameUI GamescoreButton Class` | parent | 1 | `addWindows` |
| 430 | `IG AfterGameUI AlltimeScore Class` | parent | 8 | `addWindows`, `render`, `setTeamScore`, `setScoreWindowPlayer`, `setScoreWindowIcon`, … (+3) |
| 431 | `IG AfterGameUI Rejoin Class` | parent | 9 | `update`, `addWindows`, `render`, `displayPlayerLeft`, `displayTimeLeft`, … (+4) |
| 432 | `IG FlagManager Class` | parent | 17 | `construct`, `deconstruct`, `toggle`, `open`, `close`, … (+12) |
| 433 | `IG UIFlag Class` | parent | 21 | `deconstruct`, `define`, `toggle`, `open`, `close`, … (+16) |
| 434 | `IG UIFlag AfterGameXP` | parent | 3 | `showInfo`, `getTitleText`, `getLayout` |
| 435 | `IG UIFlag AfterGameHighscore` | parent | 3 | `showInfo`, `getTitleText`, `getLayout` |
| 436 | `IG UIFlag AfterGameTeamHighscore` | parent | 3 | `showInfo`, `getTitleText`, `getLayout` |
| 437 | `IG UIFlag AfterGameTime` | parent | 8 | `update`, `setTitleField`, `showInfo`, `getTitleText`, `createWindows`, … (+3) |
| 438 | `IG UIFlag PreGameUserLeft` | parent | 3 | `showInfo`, `getTitleText`, `getLayout` |
| 439 | `Multicomponent Window Wrapper Class` | parent | 33 | `construct`, `deconstruct`, `update`, `getProperty`, `moveTo`, … (+28) |
| 440 | `Multicomponent Window Wrapper Set Class` | parent | 21 | `construct`, `deconstruct`, `update`, `define`, `show`, … (+16) |
| 441 | `IG Battleships GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 442 | `IG Rumble GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 443 | `IG Chess GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 444 | `IG TicTacToe GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 445 | `IG PenaltyShootout GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 446 | `IG Chat Bubble Info` | parent | 3 | `defineBalloon`, `renderBackground`, `renderWithWriter` |
| 447 | `hh_ig_parent_111` | parent | 2 | `construct`, `deconstruct` |
| 448 | `IG InviteResp Class` | parent | 14 | `construct`, `deconstruct`, `update`, `updateExpirationTimers`, `setAsFirstEntry`, … (+9) |
| 449 | `IG InviteSend Class` | parent | 14 | `construct`, `deconstruct`, `getUserList`, `changeUserListFilter`, `getUserListFilter`, … (+9) |
| 450 | `NOT USED IG LevelListData Class` | parent | 2 | `construct`, `deconstruct` |
| 451 | `IG PenaltyShootout GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 452 | `IG Goalkeeper GameType Class` | parent | 7 | `getAction`, `getCreateDefaults`, `getIconImage`, `getCastList`, `parseCreateGameInfo`, … (+2) |
| 453 | `IG DuckRally GameType Class` | parent | 13 | `construct`, `registerTextFallbacks`, `getAction`, `getCreateDefaults`, `getIconImage`, … (+8) |
| 454 | `IG Expedition GameType Class` | parent | 4 | `construct`, `getAction`, `nameLevel`, `parseCreateGameInfo` |
| 455 | `IG Outbreak GameType Class` | parent | 9 | `construct`, `registerTextFallbacks`, `getAction`, `getCreateDefaults`, `getIconImage`, … (+4) |
| 456 | `IG PodRacing GameType Class` | parent | 2 | `construct`, `getAction` |
| 457 | `IG Hub Class` | parent | 39 | `construct`, `deconstruct`, `Initialize`, `registerTextFallbacks`, `pollContentUpdate`, … (+34) |
| 458 | `IG HubUI Class` | parent | 6 | `construct`, `deconstruct`, `getSubComponent`, `update`, `eventProcMouseDown`, … (+1) |
| 459 | `IG HubUI Tiles Class` | parent | 36 | `construct`, `deconstruct`, `addWindows`, `getHub`, `render`, … (+31) |
| 460 | `IG GameListUI Boards Class` | parent | 5 | `construct`, `getHeaderKey`, `getHeaderIconMember`, `render`, `eventProcMouseDown` |
| 461 | `IG GameListUI Board Class` | parent | 11 | `construct`, `deconstruct`, `addWindows`, `getGameTypeFilter`, `getBoardWriter`, … (+6) |
| 462 | `IG Olympus GameType Class` | parent | 9 | `construct`, `registerTextFallbacks`, `getAction`, `getCreateDefaults`, `getIconImage`, … (+4) |
| 463 | `IG Agility GameType Class` | parent | 7 | `construct`, `registerTextFallbacks`, `getAction`, `getCreateDefaults`, `getIconImage`, … (+2) |
| 464 | `IG Construction GameType Class` | parent | 3 | `construct`, `getAction`, `parseCreateGameInfo` |
| 465 | `IG ExpeditionJournal Class` | parent | 19 | `construct`, `deconstruct`, `registerTextFallbacks`, `hasWindows`, `hasPanel`, … (+14) |
| 466 | `IG SnowCup Class` | parent | 131 | `construct`, `deconstruct`, `registerTextFallbacks`, `hasWindows`, `open`, … (+126) |
| 467 | `IG SnowCupUI Class` | parent | 5 | `construct`, `define`, `getSubComponent`, `tick`, `eventProcMouseDown` |
| 468 | `IG SnowCupUI Part Class` | parent | 35 | `construct`, `deconstruct`, `getCup`, `getBodyLayout`, `addWindows`, … (+30) |
| 469 | `IG SnowCupUI Frame Class` | parent | 4 | `addWindows`, `render`, `getPhaseText`, `eventProcMouseDown` |
| 470 | `IG SnowCupUI Team Class` | parent | 9 | `getBodyLayout`, `getOwnAccountId`, `render`, `showField`, `renderNoTeam`, … (+4) |
| 471 | `IG SnowCupUI Availability Class` | parent | 12 | `getBodyLayout`, `getGridLeft`, `getGridTop`, `getCellSize`, `render`, … (+7) |
| 472 | `IG SnowCupUI Match Class` | parent | 24 | `construct`, `getBodyLayout`, `render`, `getOpponentSide`, `accountIdOf`, … (+19) |
| 473 | `IG SnowCupUI Standings Class` | parent | 3 | `getBodyLayout`, `render`, `handleHit` |
| 474 | `IG SnowCupUI Live Class` | parent | 7 | `getBodyLayout`, `getStatusText`, `render`, `renderList`, `renderRow`, … (+2) |
| 475 | `IG SnowCupUI Page Class` | parent | 6 | `getBodyLayout`, `getStatusText`, `render`, `isAbsent`, `renderPage`, … (+1) |
| 476 | `IG SnowCupUI MatchPage Class` | parent | 4 | `renderPage`, `getWhenText`, `getColumns`, `renderSide` |
| 477 | `IG SnowCupUI TeamPage Class` | parent | 2 | `renderPage`, `getStandingText` |
| 478 | `IG SnowCupUI Profile Class` | parent | 6 | `isAbsent`, `renderPage`, `renderCareer`, `renderCupMatches`, `renderOtherMatches`, … (+1) |
| 479 | `IG SnowCupReplay Class` | parent | 32 | `construct`, `start`, `isDispatching`, `roomLeft`, `isFromCup`, … (+27) |
| 480 | `IG SnowCup Stands Class` | parent | 42 | `construct`, `deconstruct`, `registerMessages`, `send`, `readSpectators`, … (+37) |
| 481 | `IG SnowCup Report Class` | parent | 26 | `construct`, `deconstruct`, `cup`, `hasWindows`, `canReport`, … (+21) |
| 482 | `IG SnowCupUI Reports Class` | parent | 6 | `getBodyLayout`, `getStatusText`, `renderPage`, `renderReport`, `findReport`, … (+1) |
| 483 | `IG JoinedGameUI Invite Class` | parent | 15 | `construct`, `deconstruct`, `render`, `update`, `readQuery`, … (+10) |
| 484 | `IG FastFood GameType Class` | parent | 2 | `construct`, `getAction` |

### `fuse_client` (79 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1 | `Event Broker Behavior` | behavior | 21 | `registerProcedure`, `removeProcedure`, `getID`, `setID`, `getMember`, … (+16) |
| 2 | `Client Initialization Script` | movie | 3 | `startClient`, `stopClient`, `resetClient` |
| 3 | `SW3DKeepAlive` | movie | 7 | `ensureSW3DKeepAlive`, `findFreeTopChannel`, `debugSW3D`, `SW3D_expandToStage`, `SW3D_shrinkToPixel`, … (+2) |
| 4 | `Object API` | movie | 23 | `constructObjectManager`, `deconstructObjectManager`, `getObjectManager`, `createObject`, `removeObject`, … (+18) |
| 5 | `Error API` | movie | 8 | `constructErrorManager`, `deconstructErrorManager`, `getErrorManager`, `error`, `SystemAlert`, … (+3) |
| 6 | `Core Thread API` | movie | 12 | `constructThreadManager`, `deconstructThreadManager`, `getThreadManager`, `createThread`, `removeThread`, … (+7) |
| 7 | `Resource API` | movie | 16 | `constructResourceManager`, `deconstructResourceManager`, `getResourceManager`, `createMember`, `removeMember`, … (+11) |
| 8 | `CastLoad  API` | movie | 10 | `constructCastLoader`, `deconstructCastLoader`, `getCastLoadManager`, `startCastLoad`, `registerCastloadCallback`, … (+5) |
| 9 | `Download API` | movie | 9 | `constructDownloadManager`, `deconstructDownloadManager`, `getDownloadManager`, `queueDownload`, `abortDownLoad`, … (+4) |
| 10 | `Connection API` | movie | 12 | `constructConnectionManager`, `deconstructConnectionManager`, `getConnectionManager`, `createConnection`, `removeConnection`, … (+7) |
| 11 | `Sprite API` | movie | 10 | `constructSpriteManager`, `deconstructSpriteManager`, `getSpriteManager`, `getSpriteManagerProperty`, `getSpriteManagerDiagnostics`, … (+5) |
| 12 | `Timeout API` | movie | 8 | `constructTimeoutManager`, `deconstructTimeoutManager`, `getTimeoutManager`, `createTimeout`, `removeTimeout`, … (+3) |
| 13 | `Text API` | movie | 10 | `constructTextManager`, `deconstructTextManager`, `getTextManager`, `createText`, `removeText`, … (+5) |
| 14 | `String Services API` | movie | 21 | `constructStringServices`, `deconstructStringServices`, `getStringServices`, `convertToPropList`, `convertToLowerCase`, … (+16) |
| 15 | `Visualizer API` | movie | 9 | `constructVisualizerManager`, `deconstructVisualizerManager`, `getVisualizerManager`, `createVisualizer`, `removeVisualizer`, … (+4) |
| 16 | `Window API` | movie | 23 | `constructWindowManager`, `deconstructWindowManager`, `getWindowManager`, `createWindow`, `removeWindow`, … (+18) |
| 17 | `Broker Manager API` | movie | 12 | `constructBrokerManager`, `deconstructBrokerManager`, `getBrokerManager`, `createBroker`, `removeBroker`, … (+7) |
| 18 | `Variable API` | movie | 18 | `constructVariableManager`, `deconstructVariableManager`, `getVariableManager`, `createVariable`, `removeVariable`, … (+13) |
| 19 | `Write API` | movie | 8 | `constructWriterManager`, `deconstructWriterManager`, `getWriterManager`, `createWriter`, `removeWriter`, … (+3) |
| 20 | `Binary API` | movie | 6 | `constructBinaryManager`, `deconstructBinaryManager`, `getBinaryManager`, `retrieveBinaryData`, `storeBinaryData`, … (+1) |
| 21 | `Special Services API` | movie | 20 | `constructSpecialServices`, `deconstructSpecialServices`, `getSpecialServices`, `try`, `catch`, … (+15) |
| 22 | `Multiuser API` | movie | 8 | `constructMultiuserManager`, `deconstructMultiuserManager`, `getMultiuserManager`, `createMultiuser`, `removeMultiuser`, … (+3) |
| 23 | `Furniture Asset API` | movie | 3 | `furnitureAssetReady`, `requestFurnitureAsset`, `detachFurnitureAssetRequest` |
| 24 | `DropDown Class` | parent | 35 | `define`, `prepare`, `Activate`, `deactivate`, `updateData`, … (+30) |
| 25 | `Manager Template Class` | parent | 7 | `construct`, `deconstruct`, `create`, `get`, `Remove`, … (+2) |
| 26 | `Object Manager Class` | parent | 21 | `construct`, `deconstruct`, `create`, `get`, `Remove`, … (+16) |
| 27 | `Error Manager Class` | parent | 10 | `construct`, `deconstruct`, `error`, `SystemAlert`, `getDebugLevel`, … (+5) |
| 28 | `Thread Manager Class` | parent | 12 | `construct`, `deconstruct`, `create`, `Remove`, `get`, … (+7) |
| 29 | `Resource Manager Class` | parent | 21 | `construct`, `deconstruct`, `getProperty`, `setProperty`, `createMember`, … (+16) |
| 30 | `Download Manager Class` | parent | 21 | `construct`, `deconstruct`, `create`, `Remove`, `exists`, … (+16) |
| 31 | `CastLoad Manager Class` | parent | 36 | `construct`, `startCastLoad`, `registerCallback`, `resetCastLibs`, `getLoadPercent`, … (+31) |
| 32 | `Connection Manager Class` | parent | 7 | `construct`, `create`, `closeAll`, `registerListener`, `unregisterListener`, … (+2) |
| 33 | `Sprite Manager Class` | parent | 17 | `construct`, `deconstruct`, `getProperty`, `setProperty`, `getDiagnostics`, … (+12) |
| 34 | `Timeout Manager Class` | parent | 7 | `construct`, `deconstruct`, `create`, `get`, `Remove`, … (+2) |
| 35 | `Text Manager Class` | parent | 2 | `get`, `dump` |
| 36 | `String Services Class` | parent | 22 | `construct`, `getUTF8ObjInstance`, `convertToPropList`, `convertToLowerCase`, `convertToHigherCase`, … (+17) |
| 37 | `Visualizer Manager Class` | parent | 11 | `construct`, `create`, `Remove`, `Activate`, `deactivate`, … (+6) |
| 38 | `Window Manager Class` | parent | 28 | `construct`, `create`, `Remove`, `Activate`, `keepInFront`, … (+23) |
| 39 | `Broker Manager Class` | parent | 11 | `construct`, `deconstruct`, `create`, `Remove`, `register`, … (+6) |
| 40 | `Method Manager Class` | parent | 7 | `construct`, `deconstruct`, `create`, `getMethod`, `Remove`, … (+2) |
| 41 | `Binary Manager Class` | parent | 20 | `construct`, `deconstruct`, `retrieveData`, `storeData`, `addMessageToQueue`, … (+15) |
| 42 | `Writer Manager Class` | parent | 6 | `construct`, `deconstruct`, `create`, `Remove`, `get`, … (+1) |
| 43 | `Special Services Class` | parent | 30 | `construct`, `deconstruct`, `try`, `catch`, `createToolTip`, … (+25) |
| 44 | `Multiuser Manager Class` | parent | 1 | `construct` |
| 45 | `Object Base Class` | parent | 9 | `construct`, `deconstruct`, `setID`, `getID`, `delay`, … (+4) |
| 46 | `Variable Container Class` | parent | 13 | `construct`, `deconstruct`, `create`, `set`, `get`, … (+8) |
| 47 | `Download Instance Class` | parent | 6 | `define`, `addCallBack`, `getProperty`, `Activate`, `update`, … (+1) |
| 48 | `CastLoad Instance Class` | parent | 4 | `define`, `Activate`, `update`, `handlers` |
| 49 | `CastLoad Task Class` | parent | 13 | `define`, `OneCastDone`, `changeLoadingCount`, `resetPercentCounter`, `UpdateTaskPercent`, … (+8) |
| 50 | `Connection Instance Class` | parent | 44 | `construct`, `deconstruct`, `connect`, `disconnect`, `permanentTransportFailure`, … (+39) |
| 51 | `Multiuser Instance Class` | parent | 17 | `construct`, `deconstruct`, `connect`, `disconnect`, `connectionReady`, … (+12) |
| 52 | `Layout Parser Class` | parent | 6 | `construct`, `parse`, `parse_window`, `parse_element`, `parse_visual`, … (+1) |
| 53 | `Visualizer Instance Class` | parent | 35 | `construct`, `deconstruct`, `define`, `open`, `close`, … (+30) |
| 54 | `Window Instance Class` | parent | 53 | `construct`, `deconstruct`, `define`, `close`, `merge`, … (+48) |
| 55 | `Element Wrapper Class` | parent | 16 | `construct`, `deconstruct`, `define`, `add`, `show`, … (+11) |
| 56 | `Grouped Element Class` | parent | 13 | `define`, `prepare`, `moveTo`, `moveBy`, `resizeTo`, … (+8) |
| 57 | `Unique Element Class` | parent | 16 | `define`, `prepare`, `show`, `hide`, `moveTo`, … (+11) |
| 58 | `Image Wrapper Class` | parent | 21 | `prepare`, `feedImage`, `dress`, `getImage`, `clearImage`, … (+16) |
| 59 | `Text Wrapper Class` | parent | 12 | `prepare`, `dropRepeatedColours`, `setText`, `getText`, `setFont`, … (+7) |
| 60 | `Field Wrapper Class` | parent | 9 | `deconstruct`, `prepare`, `dress`, `getText`, `setText`, … (+4) |
| 61 | `Pattern Wrapper Class` | parent | 7 | `feedImage`, `moveTo`, `moveBy`, `resizeTo`, `resizeBy`, … (+2) |
| 62 | `Common Button Class` | parent | 17 | `prepare`, `setButtonImage`, `Activate`, `deactivate`, `dimLine`, … (+12) |
| 63 | `Image Button Class` | parent | 5 | `prepare`, `dress`, `changeState`, `UpdateImageObjects`, `createButtonImg` |
| 64 | `Icon Button Class` | parent | 2 | `prepare`, `createButtonImg` |
| 65 | `old DropDown Class` | parent | 20 | `define`, `prepare`, `Activate`, `deactivate`, `getSelection`, … (+15) |
| 66 | `Scrollbar Class` | parent | 30 | `deconstruct`, `define`, `prepare`, `getProperty`, `getScrollOffset`, … (+25) |
| 67 | `Event Agent Class` | parent | 7 | `construct`, `deconstruct`, `registerEvent`, `unregisterEvent`, `prepare`, … (+2) |
| 68 | `Loading Bar Class` | parent | 4 | `construct`, `deconstruct`, `define`, `prepare` |
| 69 | `Writer Class` | parent | 15 | `construct`, `deconstruct`, `define`, `render`, `renderHTML`, … (+10) |
| 70 | `Thread Instance Class` | parent | 5 | `construct`, `deconstruct`, `getInterface`, `getComponent`, `getHandler` |
| 71 | `RC4 Class` | parent | 9 | `setKey`, `encipher`, `decipher`, `preMixDecodeSbox`, `preMixEncodeSbox`, … (+4) |
| 72 | `FPS Test Class` | parent | 4 | `construct`, `deconstruct`, `update`, `eventProc` |
| 73 | `Core Thread Class` | parent | 9 | `construct`, `deconstruct`, `showLogo`, `hideLogo`, `invalidateCrapFixer`, … (+4) |
| 74 | `Visualizer Part Wrapper Class` | parent | 18 | `construct`, `deconstruct`, `define`, `addPart`, `removePart`, … (+13) |
| 75 | `UTF8 To Locale Class` | parent | 7 | `construct`, `defineLocale`, `convertToUnicode`, `convertFromUnicode`, `generateStringFromUTF8`, … (+2) |
| 76 | `Javascript Proxy` | parent | 1 | `callJavaScript` |
| 77 | `HugeInt15` | parent | 28 | `new`, `neg`, `assign`, `copyFrom`, `trim`, … (+23) |
| 78 | `Download CURL Instance Class` | parent | 16 | `new`, `define`, `addCallBack`, `getProperty`, `Activate`, … (+11) |
| 79 | `DM_CurlDetacher` | parent | 6 | `new`, `_detachProgress`, `_detach`, `_tick`, `deconstruct`, … (+1) |

### `hh_game_bb` (42 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 278 | `OLD BB Player Roomobject Class` | parent | 18 | `construct`, `deconstruct`, `roomObjectAction`, `select`, `prepare`, … (+13) |
| 279 | `OLD Bouncing Bodypart Class` | parent | 1 | `update` |
| 280 | `BB Engine Class` | parent | 7 | `construct`, `deconstruct`, `Refresh`, `createGameObject`, `updateGameObject`, … (+2) |
| 281 | `BB AvatarManager Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `updatePlayerObjectGoal` |
| 282 | `BB World Class` | parent | 9 | `construct`, `deconstruct`, `Refresh`, `update`, `removeSecondaryTask`, … (+4) |
| 283 | `BB Egomanager Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `sendSetTarget`, `handleUserCreated`, … (+3) |
| 284 | `BB Player Gameobject Class` | parent | 19 | `construct`, `deconstruct`, `define`, `update`, `executeGameObjectEvent`, … (+14) |
| 285 | `BB Powerup Gameobject Class` | parent | 8 | `construct`, `deconstruct`, `define`, `update`, `executeGameObjectEvent`, … (+3) |
| 286 | `BB Pin Gameobject Class` | parent | 7 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `createRoomObject`, … (+2) |
| 287 | `BB Powerup Roomobject Wrapper Class` | parent | 7 | `construct`, `deconstruct`, `define`, `createRoomObject`, `getRoomObject`, … (+2) |
| 288 | `BB Powerup Roomobject Class` | parent | 7 | `define`, `setAnimation`, `update`, `setFrame`, `animate`, … (+2) |
| 289 | `BB Player Roomobject Wrapper Class` | parent | 10 | `construct`, `deconstruct`, `define`, `setLocation`, `setTarget`, … (+5) |
| 290 | `BB Player Roomobject Class` | parent | 21 | `construct`, `deconstruct`, `roomObjectAction`, `select`, `prepare`, … (+16) |
| 291 | `Bouncing Bodypart Class` | parent | 1 | `update` |
| 292 | `BB Effect Animation Class` | parent | 7 | `construct`, `deconstruct`, `define`, `setLocation`, `update`, … (+2) |
| 293 | `BB Pin Roomobject Class` | parent | 7 | `define`, `setAnimation`, `update`, `setFrame`, `animate`, … (+2) |
| 294 | `BB Bottombar Class` | parent | 14 | `construct`, `deconstruct`, `Refresh`, `update`, `animatePowerupTimer`, … (+9) |
| 295 | `BB Soundmanager Class` | parent | 7 | `construct`, `deconstruct`, `Refresh`, `setGameFxState`, `setGameMusicState`, … (+2) |
| 296 | `BB Balloon Manager Class` | parent | 11 | `construct`, `deconstruct`, `Refresh`, `createBalloon`, `resetBalloons`, … (+6) |
| 297 | `BB Balloon Pulse Class` | parent | 7 | `construct`, `deconstruct`, `definePulse`, `removePulse`, `OpeningBalloon`, … (+2) |
| 298 | `BB Balloon Class` | parent | 9 | `construct`, `deconstruct`, `defineBalloon`, `UpdateBalloonPos`, `removeBalloon`, … (+4) |
| 299 | `BB GameMessageParser Class` | parent | 26 | `construct`, `deconstruct`, `Refresh`, `handle_instancelist`, `handle_gamelocation`, … (+21) |
| 300 | `BB Errormanager Class` | parent | 3 | `construct`, `deconstruct`, `Refresh` |
| 301 | `BB Countdown Class` | parent | 7 | `construct`, `deconstruct`, `Refresh`, `startGameCountdown`, `setBar`, … (+2) |
| 302 | `BB Score Class` | parent | 10 | `construct`, `deconstruct`, `Refresh`, `resumeGameTimer`, `startGameTimer`, … (+5) |
| 303 | `BB Gameover Class` | parent | 19 | `construct`, `deconstruct`, `Refresh`, `toggleWindowMode`, `removeFinalScores`, … (+14) |
| 304 | `BB Direction8 Class` | parent | 8 | `defineLine`, `defineDirection`, `getDirection`, `getUnitVectorXComponent`, `getUnitVectorYComponent`, … (+3) |
| 305 | `BB Lounge Processor Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `createSkillLevelWindow` |
| 306 | `BB Lounge AvatarManager Class` | parent | 6 | `construct`, `deconstruct`, `Refresh`, `storeCreatedAvatarInfo`, `storeSkillLevels`, … (+1) |
| 307 | `bb_lobby_0 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 308 | `BouncingLoungeMenu Interface Class` | parent | 29 | `construct`, `deconstruct`, `getWindowState`, `setWindowState`, `setNumTickets`, … (+24) |
| 309 | `BouncingLoungeMenu Component Class` | parent | 13 | `construct`, `deconstruct`, `getGameSystem`, `getUserName`, `isUserHost`, … (+8) |
| 310 | `BouncingLoungeMenu Renderer Class` | parent | 14 | `construct`, `deconstruct`, `defineWindow`, `renderButtonImages`, `renderTournamentLogo`, … (+9) |
| 311 | `bb_arena_5 Class` | parent | 7 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+2) |
| 312 | `bb_arena_1 Class` | parent | 7 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+2) |
| 313 | `bb_arena_2 Class` | parent | 7 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+2) |
| 314 | `bb_arena_3 Class` | parent | 7 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+2) |
| 315 | `bb_arena_4 Class` | parent | 7 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+2) |
| 316 | `bb_lobby_1 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 317 | `bb_lobby_2 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 318 | `bb_lobby_3 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 319 | `bb_lobby_4 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |

### `hh_shared` (42 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1216 | `Sound API` | movie | 11 | `constructSoundManager`, `deconstructSoundManager`, `getSoundManager`, `setSoundState`, `getSoundState`, … (+6) |
| 1217 | `Gift Script` | movie | 5 | `giftPresets`, `giftNeedsPreset`, `giftMessageText`, `giftMessageMaxLength`, `giftRefusalText` |
| 1218 | `Hobba Interface Class` | parent | 104 | `construct`, `deconstruct`, `ShowAlert`, `playCfhAlertSound`, `showModtoolButton`, … (+99) |
| 1219 | `Hobba Component Class` | parent | 14 | `construct`, `deconstruct`, `receive_cryforhelp`, `receive_pickedCry`, `deleteCry`, … (+9) |
| 1220 | `Hobba Handler Class` | parent | 17 | `construct`, `deconstruct`, `handle_cryforhelp`, `handle_delete_cry`, `handle_picked_cry`, … (+12) |
| 1221 | `Server Date Class` | parent | 5 | `construct`, `deconstruct`, `getDate`, `handle_date`, `regMsgList` |
| 1222 | `Connection Problem Class` | parent | 5 | `construct`, `deconstruct`, `Remove`, `showDialog`, `eventProc` |
| 1223 | `Statistics Broker Class` | parent | 3 | `construct`, `deconstruct`, `updateStats` |
| 1224 | `CLangTest` | parent | 4 | `deconstruct`, `setWord`, `testWord`, `eventProc` |
| 1225 | `Figure Converter Class COPY` | parent | 10 | `construct`, `initializeValidPartLists`, `initializeSelectablePartList`, `GenerateFigureDataToServerMode`, `checkAndFixFigure`, … (+5) |
| 1226 | `Bodypart Class COPY` | parent | 25 | `deconsturct`, `define`, `update`, `render`, `setItemObj`, … (+20) |
| 1227 | `Figure System Class` | parent | 29 | `construct`, `deconstruct`, `define`, `isFigureSystemReady`, `getAvailableSetList`, … (+24) |
| 1228 | `Figure Preview Class` | parent | 5 | `createTemplateHuman`, `getHumanPartImg`, `createHumanPartPreview`, `createTemplateFigure`, `feedHumanPreview` |
| 1229 | `Human Template Class` | parent | 7 | `deconstruct`, `define`, `getMember`, `resetTemplateHuman`, `simulateUpdate`, … (+2) |
| 1230 | `Bodypart Template Class` | parent | 22 | `deconsturct`, `define`, `update`, `render`, `setItemObj`, … (+17) |
| 1231 | `Swimmer Template Class` | parent | 12 | `define`, `getPelleFigure`, `getFigure`, `Refresh`, `setPartLists`, … (+7) |
| 1232 | `Swimpart Template Class` | parent | 25 | `deconsturct`, `define`, `update`, `render`, `setItemObj`, … (+20) |
| 1233 | `Help Tooltip Manager Class` | parent | 8 | `construct`, `deconstruct`, `createHelpTooltip`, `createTooltipToRect`, `createTooltipToPoint`, … (+3) |
| 1234 | `Ticket Window Manager Class` | parent | 8 | `construct`, `deconstruct`, `showTicketWindow`, `hideTicketWindow`, `eventProcTicketsWindow`, … (+3) |
| 1235 | `Swap Animation Class` | parent | 7 | `construct`, `deconstruct`, `define`, `setInitDelay`, `setAnimDelay`, … (+2) |
| 1236 | `Date Class` | parent | 5 | `construct`, `deconstruct`, `define`, `getLocalDateFromStr`, `getLocalDate` |
| 1237 | `Song Controller Class` | parent | 11 | `construct`, `deconstruct`, `preloadSounds`, `getSampleLoadingStatus`, `getSampleLength`, … (+6) |
| 1238 | `Song Player Class` | parent | 13 | `construct`, `deconstruct`, `startSong`, `delayedSongStart`, `stopSong`, … (+8) |
| 1239 | `Sound Channel Class` | parent | 10 | `define`, `setSoundState`, `reset`, `play`, `queue`, … (+5) |
| 1240 | `Sound Instance Class` | parent | 4 | `define`, `getProperty`, `getMember`, `dump` |
| 1241 | `Sound Manager Class` | parent | 15 | `construct`, `deconstruct`, `getProperty`, `setProperty`, `getChannel`, … (+10) |
| 1242 | `OLD Ticket Window Manager Class` | parent | 9 | `construct`, `deconstruct`, `showTicketWindow`, `ChangeWindowView`, `hideTicketWindow`, … (+4) |
| 1243 | `OLD Figure System Class` | parent | 23 | `construct`, `deconstruct`, `define`, `isFigureSystemReady`, `getAvailableSetList`, … (+18) |
| 1244 | `OLD Figure Preview Class` | parent | 7 | `createTemplateHuman`, `getHumanPartImg`, `createHumanPartPreview`, `setParts`, `createTemplateParts`, … (+2) |
| 1245 | `OLD Human Template Class` | parent | 32 | `construct`, `deconstruct`, `define`, `getMember`, `resetTemplateHuman`, … (+27) |
| 1246 | `OLD Bodypart Template Class` | parent | 22 | `deconsturct`, `define`, `update`, `render`, `setItemObj`, … (+17) |
| 1247 | `OLD Swimmer Template Class` | parent | 12 | `define`, `getPelleFigure`, `getFigure`, `Refresh`, `setPartLists`, … (+7) |
| 1248 | `OLD Swimpart Template Class` | parent | 25 | `deconsturct`, `define`, `update`, `render`, `setItemObj`, … (+20) |
| 1249 | `Figure Data Class` | parent | 26 | `construct`, `deconstruct`, `reset`, `getEditorSetList`, `getEditorColorList`, … (+21) |
| 1250 | `Profile Manager Class` | parent | 104 | `construct`, `deconstruct`, `prepareButtons`, `getProfileButtonList`, `openOrderInfoWindow`, … (+99) |
| 1251 | `Table Manager Class` | parent | 20 | `construct`, `deconstruct`, `renderTable`, `update`, `DoCallBack`, … (+15) |
| 1252 | `CFH Report Status Manager Class` | parent | 4 | `construct`, `deconstruct`, `showReports`, `closeReports` |
| 1253 | `CFH Report Status Window Class` | parent | 20 | `construct`, `deconstruct`, `openWithReports`, `closeWindow`, `setStaticText`, … (+15) |
| 1254 | `Sanction Status Manager Class` | parent | 4 | `construct`, `deconstruct`, `showSanctions`, `closeSanctions` |
| 1255 | `Sanction Status Window Class` | parent | 32 | `construct`, `deconstruct`, `openWithSanctions`, `drawAgain`, `closeWindow`, … (+27) |
| 1256 | `Outlined Text Class` | parent | 8 | `construct`, `deconstruct`, `setPrefix`, `getTexts`, `destroy`, … (+3) |
| 1257 | `Pointed Tooltip Class` | parent | 8 | `construct`, `deconstruct`, `show`, `windowID`, `isShown`, … (+3) |

### `hh_room_utils` (41 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1170 | `Safe Trader Class` | parent | 28 | `construct`, `deconstruct`, `startTrade`, `open`, `updateTradingDisabledTexts`, … (+23) |
| 1171 | `HumanExtra Sign Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `show_sign` |
| 1172 | `Select Arrow Class` | parent | 6 | `construct`, `deconstruct`, `Init`, `show`, `hide`, … (+1) |
| 1173 | `Dialog Thread Class` | parent | 21 | `construct`, `deconstruct`, `countHelpChoices`, `ShowAlert`, `showDialog`, … (+16) |
| 1174 | `Dialog Handler Class` | parent | 6 | `construct`, `deconstruct`, `handle_get_pending_response`, `handle_pending_CFHs_deleted`, `handle_cfh_sending_response`, … (+1) |
| 1175 | `Flood Blocking Class` | parent | 3 | `Init`, `deconstruct`, `update` |
| 1176 | `User Chooser Class` | parent | 8 | `construct`, `deconstruct`, `closeChooser`, `isGameRoom`, `setMode`, … (+3) |
| 1177 | `Group Info Class` | parent | 15 | `construct`, `deconstruct`, `updateGroupInformation`, `getGroupInformation`, `getGroupLogoMemberNum`, … (+10) |
| 1178 | `Ad Manager` | parent | 12 | `construct`, `deconstruct`, `hideAd`, `showAd`, `Init`, … (+7) |
| 1179 | `Interstitial Manager` | parent | 16 | `construct`, `deconstruct`, `Init`, `getInterstitialMemNum`, `getInterstitialLink`, … (+11) |
| 1180 | `Badge Effect Class` | parent | 4 | `construct`, `deconstruct`, `Init`, `update` |
| 1181 | `Furni Chooser Class` | parent | 7 | `construct`, `deconstruct`, `showList`, `close`, `update`, … (+2) |
| 1182 | `Badge Manager Class` | parent | 25 | `construct`, `deconstruct`, `openBadgeWindow`, `closeBadgeWindow`, `openAchievementsWindow`, … (+20) |
| 1183 | `Object Mover Class` | parent | 20 | `construct`, `deconstruct`, `define`, `close`, `clear`, … (+15) |
| 1184 | `Container Hand Class` | parent | 29 | `construct`, `deconstruct`, `open`, `close`, `openClose`, … (+24) |
| 1185 | `Doorbell Class` | parent | 10 | `construct`, `deconstruct`, `addDoorbellRinger`, `removeRingingUser`, `removeFromList`, … (+5) |
| 1186 | `Ignore List Class` | parent | 11 | `construct`, `deconstruct`, `initIgnoreList`, `getIgnoreStatus`, `setIgnoreStatus`, … (+6) |
| 1187 | `Shadow Manager` | parent | 7 | `construct`, `deconstruct`, `define`, `addShadow`, `removeShadow`, … (+2) |
| 1188 | `Info Stand Class` | parent | 11 | `construct`, `deconstruct`, `showInfostand`, `hideInfoStand`, `showObjectInfo`, … (+6) |
| 1189 | `OneWayDoor Manager Class` | parent | 4 | `construct`, `deconstruct`, `changeStatus`, `regMessageListener` |
| 1190 | `Chat Manager` | parent | 12 | `construct`, `deconstruct`, `clearChat`, `enterChatMessage`, `setAvatarSpeakAndGesture`, … (+7) |
| 1191 | `Chat Display` | parent | 17 | `construct`, `deconstruct`, `startUpdate`, `clearAll`, `showBalloons`, … (+12) |
| 1192 | `Chat Bubble Normal` | parent | 15 | `construct`, `deconstruct`, `defineBalloon`, `eventProcUserSelect`, `showBalloon`, … (+10) |
| 1193 | `Chat Bubble Unheard` | parent | 4 | `construct`, `deconstruct`, `define`, `update` |
| 1194 | `Chat Bubble Info Basic` | parent | 11 | `construct`, `deconstruct`, `defineBalloon`, `showBalloon`, `moveVerticallyBy`, … (+6) |
| 1195 | `RoomEvent List Class` | parent | 6 | `construct`, `deconstruct`, `setEvents`, `generateTestData`, `renderListImage`, … (+1) |
| 1196 | `RoomEvent Browser Class` | parent | 17 | `construct`, `deconstruct`, `hide`, `Remove`, `editEvent`, … (+12) |
| 1197 | `Details Bubble Class` | parent | 8 | `construct`, `deconstruct`, `createWithContent`, `updateBubble`, `destroy`, … (+3) |
| 1198 | `Badge List Class` | parent | 9 | `construct`, `deconstruct`, `render`, `getBadgeAt`, `renderAchievements`, … (+4) |
| 1199 | `Infofeed Interface Class` | parent | 20 | `construct`, `deconstruct`, `hide`, `toggleMode`, `minimize`, … (+15) |
| 1200 | `Infofeed Component Class` | parent | 18 | `test`, `construct`, `deconstruct`, `getItem`, `getItemCount`, … (+13) |
| 1201 | `Infofeed Handler Class` | parent | 6 | `construct`, `deconstruct`, `badgeReceivedAndReady`, `handleActivityPointNotification`, `handleRespectNotification`, … (+1) |
| 1202 | `Infofeed Item Base Class` | parent | 15 | `construct`, `deconstruct`, `define`, `renderMinDefault`, `renderMin`, … (+10) |
| 1203 | `Infofeed Item newbadge Class` | parent | 2 | `feedContentText`, `feedContentImage` |
| 1204 | `Infofeed Item help Class` | parent | 4 | `feedContentText`, `feedContentImage`, `feedTopic`, `getShowOnCreate` |
| 1205 | `Respect Manager Class` | parent | 6 | `construct`, `deconstruct`, `externalGiveRespect`, `getRespectCount`, `substractRespectCount`, … (+1) |
| 1206 | `Chat Bubble Info Respect` | parent | 12 | `construct`, `deconstruct`, `defineBalloon`, `showBalloon`, `moveVerticallyBy`, … (+7) |
| 1207 | `Chat Bubble Sing` | parent | 15 | `construct`, `deconstruct`, `defineBalloon`, `eventProcUserSelect`, `showBalloon`, … (+10) |
| 1208 | `Cloud Animation Effect Class` | parent | 6 | `construct`, `deconstruct`, `removeFromObjectManager`, `defineWithSprite`, `define`, … (+1) |
| 1209 | `Performer Song Selector Class` | parent | 7 | `construct`, `deconstruct`, `open`, `close`, `getWindowObj`, … (+2) |
| 1210 | `Judge Tool Class` | parent | 6 | `construct`, `deconstruct`, `close`, `setState`, `updatePerformerInfo`, … (+1) |

### `hh_ig_gamesys` (29 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 622 | `IntVectorInterface` | movie | 2 | `initIntVector`, `intvector` |
| 623 | `Gamesystem Facade Class` | parent | 73 | `construct`, `deconstruct`, `defineClient`, `getNumTickets`, `getSpectatorModeFlag`, … (+68) |
| 624 | `Gamesystem Manager Class` | parent | 6 | `construct`, `deconstruct`, `getFacade`, `removeFacade`, `createGamesystem`, … (+1) |
| 625 | `Gamesystem Subsystem Base Class` | parent | 13 | `construct`, `deconstruct`, `defineClient`, `getSystemId`, `getMessageSender`, … (+8) |
| 626 | `Gamesystem Baselogic Class` | parent | 29 | `construct`, `deconstruct`, `defineClient`, `leaveRoom`, `initVariables`, … (+24) |
| 627 | `Gamesystem Messagesender Class` | parent | 20 | `construct`, `deconstruct`, `setInstanceListUpdates`, `sendGetInstanceList`, `sendObserveInstance`, … (+15) |
| 628 | `Gamesystem Messagehandler Class` | parent | 5 | `construct`, `deconstruct`, `defineClient`, `handle_message`, `regMsgList` |
| 629 | `Gamesystem Procmanager Class` | parent | 9 | `construct`, `deconstruct`, `defineClient`, `distributeEvent`, `defineProcessors`, … (+4) |
| 630 | `Gamesystem StandardMessageParser Class` | parent | 22 | `construct`, `deconstruct`, `Refresh`, `handle_msgstruct_numtickets`, `handle_msgstruct_notickets`, … (+17) |
| 631 | `Gamesystem Processor Base Class` | parent | 7 | `construct`, `deconstruct`, `setID`, `handleUpdate`, `Refresh`, … (+2) |
| 632 | `Gamesystem World Class` | parent | 25 | `construct`, `deconstruct`, `storeHeightMapArray`, `storeHeightmap`, `createTileGrid`, … (+20) |
| 633 | `Gamesystem Component Class` | parent | 22 | `construct`, `deconstruct`, `defineClient`, `getCollision`, `update`, … (+17) |
| 634 | `Gamesystem Collision Class` | parent | 6 | `construct`, `deconstruct`, `testForObjectToObjectCollision`, `TestPointToCircleCollision`, `TestCircleToCircleCollision`, … (+1) |
| 635 | `Gamesystem Gameobject Class` | parent | 24 | `setObjectId`, `getObjectId`, `setGameObjectProperty`, `getGameObjectProperty`, `getActive`, … (+19) |
| 636 | `CGameComponent` | parent | 22 | `construct`, `deconstruct`, `StartMinigameEngine`, `stopMinigameEngine`, `getNewTurnContainer`, … (+17) |
| 637 | `Empty class` | parent | 2 | `construct`, `deconstruct` |
| 638 | `Gamesystem Location Class` | parent | 12 | `define`, `setLocation`, `setLoc`, `getLoc`, `getLocation`, … (+7) |
| 639 | `Gamesystem Tile Class` | parent | 25 | `construct`, `deconstruct`, `define`, `addContent`, `removeContent`, … (+20) |
| 640 | `Gamesystem Geometry Class` | parent | 8 | `direction8to360`, `direction360to8`, `validateDirection360Value`, `validateDirection8Value`, `rotateDirection45DegreesCW`, … (+3) |
| 641 | `Gamesystem Squareroot Class` | parent | 3 | `construct`, `deconstruct`, `fast_sqrt` |
| 642 | `Gamesystem Tile LineOfSight Class` | parent | 3 | `construct`, `deconstruct`, `testForLineOfSight` |
| 643 | `CIterateSeed` | parent | 7 | `TestSeed`, `IterateSeed`, `getRandomNumber`, `BitLeft`, `BitRight`, … (+2) |
| 644 | `CMinigameHandlerPrototype` | parent | 11 | `construct`, `deconstruct`, `SetSyncState`, `OnStartStage`, `OnEndStage`, … (+6) |
| 645 | `CVelocityTbl` | parent | 4 | `construct`, `ValidateDirValue`, `GetBaseVelX`, `GetBaseVelY` |
| 646 | `CTurnContainer` | parent | 13 | `construct`, `deconstruct`, `AddElement`, `SetNumber`, `SetChecksum`, … (+8) |
| 647 | `CRoomObjectManager` | parent | 10 | `construct`, `deconstruct`, `clearAll`, `FreeAll`, `Reserve`, … (+5) |
| 648 | `CComponentToAngle` | parent | 2 | `construct`, `getAngleFromComponents` |
| 649 | `CIntVector` | parent | 10 | `new`, `ilk`, `length`, `add`, `substract`, … (+5) |
| 650 | `Game Team Marker Class` | parent | 11 | `construct`, `deconstruct`, `memberNames`, `teamColour`, `teamColours`, … (+6) |

### `hh_gamesys` (26 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 326 | `IntVectorInterface` | movie | 2 | `initIntVector`, `intvector` |
| 327 | `Gamesystem Facade Class` | parent | 55 | `construct`, `deconstruct`, `defineClient`, `getNumTickets`, `getSpectatorModeFlag`, … (+50) |
| 328 | `Gamesystem Manager Class` | parent | 6 | `construct`, `deconstruct`, `getFacade`, `removeFacade`, `createGamesystem`, … (+1) |
| 329 | `Gamesystem Subsystem Base Class` | parent | 13 | `construct`, `deconstruct`, `defineClient`, `getSystemId`, `getMessageSender`, … (+8) |
| 330 | `Gamesystem Baselogic Class` | parent | 32 | `construct`, `deconstruct`, `defineClient`, `leaveRoom`, `initVariables`, … (+27) |
| 331 | `Gamesystem Messagesender Class` | parent | 19 | `construct`, `deconstruct`, `setInstanceListUpdates`, `sendGetInstanceList`, `sendObserveInstance`, … (+14) |
| 332 | `Gamesystem Messagehandler Class` | parent | 5 | `construct`, `deconstruct`, `defineClient`, `handle_message`, `regMsgList` |
| 333 | `Gamesystem Procmanager Class` | parent | 6 | `construct`, `deconstruct`, `defineClient`, `distributeEvent`, `defineProcessors`, … (+1) |
| 334 | `Gamesystem StandardMessageParser Class` | parent | 22 | `construct`, `deconstruct`, `Refresh`, `handle_msgstruct_numtickets`, `handle_msgstruct_notickets`, … (+17) |
| 335 | `Gamesystem Processor Base Class` | parent | 7 | `construct`, `deconstruct`, `setID`, `handleUpdate`, `Refresh`, … (+2) |
| 336 | `Gamesystem World Class` | parent | 16 | `construct`, `deconstruct`, `storeHeightmap`, `storeObjects`, `initLocation`, … (+11) |
| 337 | `Gamesystem Component Class` | parent | 16 | `construct`, `deconstruct`, `defineClient`, `getCollision`, `update`, … (+11) |
| 338 | `Gamesystem Collision Class` | parent | 6 | `construct`, `deconstruct`, `testForObjectToObjectCollision`, `TestPointToCircleCollision`, `TestCircleToCircleCollision`, … (+1) |
| 339 | `Gamesystem Gameobject Class` | parent | 23 | `setObjectId`, `getObjectId`, `setGameObjectProperty`, `getGameObjectProperty`, `getActive`, … (+18) |
| 340 | `CGameComponent` | parent | 21 | `construct`, `deconstruct`, `StartMinigameEngine`, `stopMinigameEngine`, `getNewTurnContainer`, … (+16) |
| 341 | `Gamesystem Location Class` | parent | 11 | `define`, `setLocation`, `setLoc`, `getLoc`, `getLocation`, … (+6) |
| 342 | `Gamesystem Tile Class` | parent | 16 | `construct`, `deconstruct`, `define`, `addContent`, `removeContent`, … (+11) |
| 343 | `Gamesystem Geometry Class` | parent | 7 | `direction360to8`, `validateDirection360Value`, `validateDirection8Value`, `rotateDirection45DegreesCW`, `rotateDirection45DegreesCCW`, … (+2) |
| 344 | `Gamesystem Squareroot Class` | parent | 3 | `construct`, `deconstruct`, `fast_sqrt` |
| 345 | `CIterateSeed` | parent | 7 | `TestSeed`, `IterateSeed`, `getRandomNumber`, `BitLeft`, `BitRight`, … (+2) |
| 346 | `CMinigameHandlerPrototype` | parent | 11 | `construct`, `deconstruct`, `SetSyncState`, `OnStartStage`, `OnEndStage`, … (+6) |
| 347 | `CVelocityTbl` | parent | 4 | `construct`, `ValidateDirValue`, `GetBaseVelX`, `GetBaseVelY` |
| 348 | `CTurnContainer` | parent | 13 | `construct`, `deconstruct`, `AddElement`, `SetNumber`, `SetChecksum`, … (+8) |
| 349 | `CRoomObjectManager` | parent | 10 | `construct`, `deconstruct`, `clearAll`, `FreeAll`, `Reserve`, … (+5) |
| 350 | `CComponentToAngle` | parent | 2 | `construct`, `getAngleFromComponents` |
| 351 | `CIntVector` | parent | 10 | `new`, `ilk`, `length`, `add`, `substract`, … (+5) |

### `hh_bbinterface` (24 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 88 | `bb_lobby_0 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 89 | `bb_lobby_1 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 90 | `bb_lobby_2 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 91 | `bb_lobby_3 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 92 | `bb_lobby_4 Class` | parent | 3 | `construct`, `deconstruct`, `setLoungePalette` |
| 93 | `bb_arena_0 Class` | parent | 8 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+3) |
| 94 | `bb_arena_1 Class` | parent | 8 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+3) |
| 95 | `bb_arena_2 Class` | parent | 8 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+3) |
| 96 | `bb_arena_3 Class` | parent | 8 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+3) |
| 97 | `bb_arena_4 Class` | parent | 8 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+3) |
| 98 | `BB Countdown Class` | parent | 7 | `construct`, `deconstruct`, `Refresh`, `startGameCountdown`, `setBar`, … (+2) |
| 99 | `BB AvatarManager Class` | parent | 10 | `construct`, `deconstruct`, `Refresh`, `createRoomObject`, `deleteRoomObject`, … (+5) |
| 100 | `BB World Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `update`, `removeSecondaryTask`, … (+3) |
| 101 | `BB Score Class` | parent | 10 | `construct`, `deconstruct`, `Refresh`, `resumeGameTimer`, `startGameTimer`, … (+5) |
| 102 | `BB Gameover Class` | parent | 17 | `construct`, `deconstruct`, `Refresh`, `toggleWindowMode`, `removeFinalScores`, … (+12) |
| 103 | `BB Errormanager Class` | parent | 3 | `construct`, `deconstruct`, `Refresh` |
| 104 | `Bouncing Human Class` | parent | 14 | `construct`, `deconstruct`, `select`, `prepare`, `adjustScreenLoc`, … (+9) |
| 105 | `Bouncing Bodypart Class` | parent | 1 | `update` |
| 106 | `BB Lounge Processor Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `createSkillLevelWindow` |
| 107 | `BB Lounge AvatarManager Class` | parent | 6 | `construct`, `deconstruct`, `Refresh`, `storeCreatedAvatarInfo`, `storeSkillLevels`, … (+1) |
| 108 | `BouncingLoungeMenu Interface Class` | parent | 25 | `construct`, `deconstruct`, `getWindowState`, `setWindowState`, `setNumTickets`, … (+20) |
| 109 | `BouncingLoungeMenu Component Class` | parent | 13 | `construct`, `deconstruct`, `getGameSystem`, `getUserName`, `isUserHost`, … (+8) |
| 110 | `BouncingLoungeMenu Renderer Class` | parent | 12 | `construct`, `deconstruct`, `defineWindow`, `renderButtonImages`, `renderTournamentLogo`, … (+7) |
| 111 | `BB GameMessageParser Class` | parent | 19 | `construct`, `deconstruct`, `Refresh`, `handle_instancelist`, `handle_gameinstance`, … (+14) |

### `hh_ig_game_bb` (24 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 498 | `BB Engine Class` | parent | 7 | `construct`, `deconstruct`, `Refresh`, `createGameObject`, `updateGameObject`, … (+2) |
| 499 | `BB AvatarManager Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `updatePlayerObjectGoal` |
| 500 | `BB World Class` | parent | 9 | `construct`, `deconstruct`, `Refresh`, `update`, `removeSecondaryTask`, … (+4) |
| 501 | `BB Egomanager Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `sendSetTarget`, `handleUserCreated`, … (+3) |
| 502 | `BB Player Gameobject Class` | parent | 19 | `construct`, `deconstruct`, `define`, `update`, `executeGameObjectEvent`, … (+14) |
| 503 | `BB Powerup Gameobject Class` | parent | 8 | `construct`, `deconstruct`, `define`, `update`, `executeGameObjectEvent`, … (+3) |
| 504 | `BB Pin Gameobject Class` | parent | 7 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `createRoomObject`, … (+2) |
| 505 | `BB Powerup Roomobject Wrapper Class` | parent | 7 | `construct`, `deconstruct`, `define`, `createRoomObject`, `getRoomObject`, … (+2) |
| 506 | `BB Powerup Roomobject Class` | parent | 7 | `define`, `setAnimation`, `update`, `setFrame`, `animate`, … (+2) |
| 507 | `BB Player Roomobject Wrapper Class` | parent | 10 | `construct`, `deconstruct`, `define`, `setLocation`, `setTarget`, … (+5) |
| 508 | `BB Player Roomobject Class` | parent | 22 | `construct`, `deconstruct`, `roomObjectAction`, `select`, `prepare`, … (+17) |
| 509 | `Bouncing Bodypart Class` | parent | 1 | `update` |
| 510 | `BB Effect Animation Class` | parent | 7 | `construct`, `deconstruct`, `define`, `setLocation`, `update`, … (+2) |
| 511 | `BB Pin Roomobject Class` | parent | 7 | `define`, `setAnimation`, `update`, `setFrame`, `animate`, … (+2) |
| 512 | `BB Bottombar Class` | parent | 15 | `construct`, `deconstruct`, `Refresh`, `showBar`, `update`, … (+10) |
| 513 | `BB Soundmanager Class` | parent | 5 | `construct`, `deconstruct`, `Refresh`, `playGameSound`, `setGameMusic` |
| 514 | `BB Balloon Manager Class` | parent | 11 | `construct`, `deconstruct`, `Refresh`, `createBalloon`, `resetBalloons`, … (+6) |
| 515 | `BB Balloon Pulse Class` | parent | 7 | `construct`, `deconstruct`, `definePulse`, `removePulse`, `OpeningBalloon`, … (+2) |
| 516 | `BB Balloon Class` | parent | 9 | `construct`, `deconstruct`, `defineBalloon`, `UpdateBalloonPos`, `removeBalloon`, … (+4) |
| 517 | `BB GameMessageParser Class` | parent | 26 | `construct`, `deconstruct`, `Refresh`, `handle_instancelist`, `handle_gameinstance`, … (+21) |
| 518 | `BB Errormanager Class` | parent | 3 | `construct`, `deconstruct`, `Refresh` |
| 519 | `BB Score Class` | parent | 10 | `construct`, `deconstruct`, `Refresh`, `resumeGameTimer`, `startGameTimer`, … (+5) |
| 520 | `BB Direction8 Class` | parent | 8 | `defineLine`, `defineDirection`, `getDirection`, `getUnitVectorXComponent`, `getUnitVectorYComponent`, … (+3) |
| 521 | `BB Arena Class` | parent | 6 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `eventProcRoom`, … (+1) |

### `hh_ig_game_snowwar` (22 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 600 | `Snowwar AvatarManager Class` | parent | 7 | `construct`, `deconstruct`, `Refresh`, `setAvatarEventListener`, `eventProcSnowwarUserClick`, … (+2) |
| 601 | `Snowwar Engine Class` | parent | 9 | `construct`, `deconstruct`, `Refresh`, `createStoredObjects`, `createGameObject`, … (+4) |
| 602 | `Snowwar GameFieldManager Class` | parent | 9 | `construct`, `deconstruct`, `Refresh`, `processRoomReady`, `registerEventProc`, … (+4) |
| 603 | `Snowwar GameMessageParser Class` | parent | 27 | `construct`, `deconstruct`, `Refresh`, `store_heightmap`, `store_passive_objects`, … (+22) |
| 604 | `Snowwar Player Gameobject Class` | parent | 3 | `construct`, `deconstruct`, `removeControllingAvatar` |
| 605 | `Snowwar Avatar Gameobject Class` | parent | 23 | `construct`, `deconstruct`, `define`, `update`, `executeGameObjectEvent`, … (+18) |
| 606 | `Snowwar Snowball Gameobject Class` | parent | 9 | `deconstruct`, `define`, `calculateFlightPath`, `calculateFrameMovement`, `testCollisionWithGround`, … (+4) |
| 607 | `Snowwar Snowballmachine Gameobject Class` | parent | 11 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `getBallCount`, … (+6) |
| 608 | `Snowwar Hit Animation Class` | parent | 6 | `construct`, `deconstruct`, `define`, `update`, `createSprites`, … (+1) |
| 609 | `Snowwar Score Class` | parent | 15 | `construct`, `deconstruct`, `Refresh`, `setTeamNumber`, `getOwnScore`, … (+10) |
| 610 | `Snowwar Statusbar Class` | parent | 19 | `construct`, `deconstruct`, `Refresh`, `showBar`, `syncUpdate`, … (+14) |
| 611 | `Snowwar Avatar Roomobject Wrapper Class` | parent | 11 | `construct`, `deconstruct`, `define`, `gameObjectMoveDone`, `gameObjectAction`, … (+6) |
| 612 | `Snowwar Avatar Roomobject Class` | parent | 29 | `construct`, `deconstruct`, `define`, `select`, `handleAvatarClick`, … (+24) |
| 613 | `Snowwar Avatar Roomobject Bodypart Class` | parent | 1 | `update` |
| 614 | `Snowwar Snowballmachine Roomobject Wrapper Class` | parent | 8 | `construct`, `deconstruct`, `define`, `render`, `animate`, … (+3) |
| 615 | `Snowwar Snowballmachine Roomobject Class` | parent | 4 | `define`, `setFrame`, `animate`, `select` |
| 616 | `Snowwar Avatar Hiliter Class` | parent | 3 | `display`, `hide`, `getNameFieldMember` |
| 617 | `Snowwar Minigame Handler Extension` | parent | 11 | `construct`, `deconstruct`, `SetSyncState`, `OnStartStage`, `OnEndStage`, … (+6) |
| 618 | `Snowwar Arena Class` | parent | 5 | `construct`, `deconstruct`, `prepare`, `handleUserCreated`, `hideArrowHiliter` |
| 619 | `Snowwar Errormanager Class` | parent | 3 | `construct`, `deconstruct`, `Refresh` |
| 620 | `Snowwar Teamview Class` | parent | 61 | `construct`, `deconstruct`, `getDrawCount`, `getHeadBuilds`, `isHudBroken`, … (+56) |
| 621 | `Snowwar Teamcall Class` | parent | 19 | `construct`, `deconstruct`, `registerMessages`, `callingTeam`, `send`, … (+14) |

### `hh_cat_code` (21 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 124 | `Catalogue Component Class` | parent | 37 | `construct`, `deconstruct`, `editModeOn`, `getLanguage`, `getPetRaces`, … (+32) |
| 125 | `Catalogue Handler Class` | parent | 14 | `construct`, `deconstruct`, `handle_purchase_ok`, `handle_purchase_error`, `handle_purchase_nobalance`, … (+9) |
| 126 | `Product Preview Class` | parent | 13 | `construct`, `deconstruct`, `define`, `getPicture`, `flipImage`, … (+8) |
| 127 | `Catalogue Loader Class` | parent | 5 | `construct`, `deconstruct`, `showLoadingScreen`, `hideLoadingScreen`, `update` |
| 128 | `Catalogue spaces Class` | parent | 11 | `construct`, `deconstruct`, `nightChanged`, `define`, `setWallPaper`, … (+6) |
| 129 | `Catalogue plasto Class` | parent | 11 | `construct`, `deconstruct`, `nightChanged`, `define`, `renderSmallIcons`, … (+6) |
| 130 | `Catalogue trophies Class` | parent | 12 | `construct`, `deconstruct`, `nightChanged`, `define`, `setDate`, … (+7) |
| 131 | `Catalogue pets Class` | parent | 14 | `construct`, `deconstruct`, `nightChanged`, `sinkNameBox`, `define`, … (+9) |
| 132 | `Catalogue pets2 Class` | parent | 3 | `construct`, `deconstruct`, `eventProc` |
| 133 | `Catalogue soundmachine Class` | parent | 8 | `construct`, `deconstruct`, `define`, `setPreviewState`, `prepareItemPreview`, … (+3) |
| 134 | `Deal Preview Class` | parent | 9 | `construct`, `deconstruct`, `define`, `getPicture`, `renderDealPreviewImage`, … (+4) |
| 135 | `Catalogue Interface Class` | parent | 109 | `construct`, `deconstruct`, `nightChanged`, `placePicture`, `writeIn`, … (+104) |
| 136 | `OLD Catalogue spaces Class` | parent | 5 | `construct`, `define`, `setWallPaper`, `setFloorPattern`, `eventProc` |
| 137 | `Treeview Class` | parent | 7 | `construct`, `deconstruct`, `define`, `getRootNode`, `getInterface`, … (+2) |
| 138 | `Treeview Interface Class` | parent | 17 | `construct`, `deconstruct`, `feedData`, `define`, `getImage`, … (+12) |
| 139 | `Treeview Node Class` | parent | 13 | `construct`, `deconstruct`, `feedData`, `getData`, `addChild`, … (+8) |
| 140 | `Treeview Node Renderer Class` | parent | 11 | `construct`, `deconstruct`, `define`, `setState`, `select`, … (+6) |
| 141 | `Catalogue bookdesign Class` | parent | 22 | `construct`, `deconstruct`, `setColours`, `nightChanged`, `define`, … (+17) |
| 142 | `Catalogue statuestudio Class` | parent | 45 | `construct`, `deconstruct`, `setColours`, `nightChanged`, `define`, … (+40) |
| 143 | `Catalogue holofriends Class` | parent | 28 | `construct`, `deconstruct`, `setColours`, `nightChanged`, `define`, … (+23) |
| 144 | `Holofriend Finder Class` | parent | 7 | `construct`, `deconstruct`, `regMsgList`, `find`, `ask`, … (+2) |

### `hh_fishing` (20 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 246 | `Fishing Interface Class` | parent | 131 | `construct`, `deconstruct`, `remoteMemberReady`, `requestInitialDerbyState`, `startFishing`, … (+126) |
| 247 | `Fishing Component Class` | parent | 46 | `construct`, `deconstruct`, `getFishPediaManager`, `getKrakenManager`, `startFishing`, … (+41) |
| 248 | `Fishing Handler Class` | parent | 21 | `construct`, `deconstruct`, `handle_fishing_status`, `handle_start_fishing`, `handle_end_fishing`, … (+16) |
| 249 | `Fishing Product Preview Class` | parent | 13 | `construct`, `deconstruct`, `define`, `getPicture`, `flipImage`, … (+8) |
| 250 | `Fish-O-Pedia Manager Class` | parent | 34 | `construct`, `deconstruct`, `openFishPedia`, `closeFishPedia`, `changePage`, … (+29) |
| 251 | `Kraken Manager Class` | parent | 84 | `construct`, `deconstruct`, `registerMessages`, `handleRoomMessage`, `roomLeft`, … (+79) |
| 252 | `Kraken Class` | parent | 14 | `define`, `deconstruct`, `hold`, `release`, `isHeld`, … (+9) |
| 253 | `Kraken Horn Class` | parent | 3 | `define`, `markKrakenLamp`, `select` |
| 254 | `Kraken Hud Class` | parent | 31 | `construct`, `deconstruct`, `show`, `hide`, `flashHealth`, … (+26) |
| 255 | `Kraken Reel Class` | parent | 59 | `construct`, `deconstruct`, `start`, `ink`, `setHeave`, … (+54) |
| 256 | `Kraken Throw Class` | parent | 12 | `construct`, `deconstruct`, `start`, `stop`, `update`, … (+7) |
| 257 | `Kraken Rain Class` | parent | 7 | `construct`, `deconstruct`, `setStorm`, `stop`, `reserve`, … (+2) |
| 258 | `Kraken Trade Class` | parent | 33 | `construct`, `deconstruct`, `open`, `close`, `request`, … (+28) |
| 259 | `Kraken Harpoon Class` | parent | 56 | `construct`, `deconstruct`, `stop`, `throwOwn`, `reloading`, … (+51) |
| 260 | `Kraken Pier Front Class` | parent | 6 | `construct`, `deconstruct`, `show`, `update`, `stop`, … (+1) |
| 261 | `Kraken Deep Class` | parent | 27 | `construct`, `deconstruct`, `start`, `stop`, `isRunning`, … (+22) |
| 262 | `Kraken Lines Class` | parent | 27 | `construct`, `deconstruct`, `reset`, `stop`, `tug`, … (+22) |
| 263 | `Kraken Wake Class` | parent | 36 | `construct`, `deconstruct`, `stop`, `isBusy`, `owns`, … (+31) |
| 264 | `Kraken Stage Class` | parent | 40 | `construct`, `deconstruct`, `reset`, `fightEnded`, `stage`, … (+35) |
| 265 | `Kraken Strike Class` | parent | 21 | `construct`, `deconstruct`, `start`, `stop`, `hasStruck`, … (+16) |

### `hh_window_tool` (20 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1273 | `Id Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1274 | `Piece Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1275 | `Clientrect Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1276 | `Button Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1277 | `Dropmenu Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1278 | `Text Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1279 | `Scrollbar Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1280 | `Image Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1281 | `Roomdata Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1282 | `Hiliter Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1283 | `LocZ Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1284 | `Palette Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1285 | `Cursor Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1286 | `Link Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1287 | `Scale Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1288 | `Room Wrapper ID Definer` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1289 | `Swap Animation Definer` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 1290 | `Window Recording` | movie | 7 | `recordWindow`, `recordVisual`, `recordRoom`, `recordFrame`, `record`, … (+2) |
| 1291 | `SetDefaultFont` | movie | 1 | `SetDefaultFont` |
| 1292 | `Window Utilities` | movie | 2 | `printPaletteRefs`, `printExternalRefs` |

### `hh_room_private` (19 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1096 | `hh_room_private_movie_28` | movie | 0 |  |
| 1097 | `Private Room Engine Class` | parent | 14 | `construct`, `deconstruct`, `prepare`, `setProperty`, `setWallPaper`, … (+9) |
| 1098 | `Wall Door Class` | parent | 2 | `prepare`, `getInfo` |
| 1099 | `Landscape Manager` | parent | 15 | `construct`, `deconstruct`, `insertWallMaskItem`, `removeWallMaskItem`, `setActivate`, … (+10) |
| 1100 | `Landscape Background Manager` | parent | 15 | `construct`, `deconstruct`, `define`, `requiresUpdate`, `getImage`, … (+10) |
| 1101 | `Landscape Animation Manager` | parent | 13 | `construct`, `deconstruct`, `define`, `requiresUpdate`, `initAnimation`, … (+8) |
| 1102 | `Wall Mask Manager` | parent | 9 | `construct`, `deconstruct`, `requiresUpdate`, `getMask`, `insertWallMaskItem`, … (+4) |
| 1103 | `Landscape Cloud` | parent | 8 | `construct`, `deconstruct`, `define`, `saveNextTurnPoint`, `getLocV`, … (+3) |
| 1104 | `DEPR_Landscape Cloud` | parent | 5 | `construct`, `deconstruct`, `define`, `updateAnim`, `render` |
| 1105 | `Exterior Room Engine Class` | parent | 7 | `construct`, `deconstruct`, `prepare`, `setProperty`, `renderRoomBackground`, … (+2) |
| 1106 | `Planet Room Engine Class` | parent | 8 | `construct`, `deconstruct`, `update`, `prepare`, `setProperty`, … (+3) |
| 1107 | `UnderWater Room Engine Class` | parent | 10 | `construct`, `deconstruct`, `update`, `resetFish`, `randomRange`, … (+5) |
| 1108 | `Redbrick District Room Engine Class` | parent | 36 | `construct`, `deconstruct`, `update`, `resetCar`, `setupCrocBlink`, … (+31) |
| 1109 | `CloudMountain Room Engine Class` | parent | 12 | `construct`, `deconstruct`, `update`, `updateSpriteMotion`, `updateSpriteAnimation`, … (+7) |
| 1110 | `Sewer Room Engine Class` | parent | 22 | `construct`, `deconstruct`, `update`, `updateSpriteMotion`, `updateRiverSprite`, … (+17) |
| 1111 | `Petal Plaza Engine Class` | parent | 22 | `construct`, `deconstruct`, `update`, `updateSpriteMotion`, `updateRiverSprite`, … (+17) |
| 1112 | `Anniversary Hallway Engine Class` | parent | 22 | `construct`, `deconstruct`, `update`, `setupVehicles`, `updateVehicle`, … (+17) |
| 1113 | `Olympus Room Engine Class` | parent | 26 | `construct`, `deconstruct`, `prepare`, `setProperty`, `getCameraBounds`, … (+21) |
| 1114 | `Diner Room Engine Class` | parent | 13 | `construct`, `deconstruct`, `update`, `walkDucks`, `roadClear`, … (+8) |

### `hh_room_pool` (17 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1079 | `compressString_and_decompressString` | movie | 4 | `compressString`, `decompressString`, `int2hex`, `hex2int` |
| 1080 | `Pellehyppy Interface Class` | parent | 16 | `construct`, `deconstruct`, `openUimakoppi`, `closeUimaKoppi`, `changeUimakoppiWindow`, … (+11) |
| 1081 | `Pellehyppy Component Class` | parent | 10 | `construct`, `deconstruct`, `openUimakoppi`, `closeUimaKoppi`, `poolUpView`, … (+5) |
| 1082 | `Pellehyppy Handler Class` | parent | 9 | `construct`, `deconstruct`, `handle_openuimakoppi`, `handle_closeuimakoppi`, `handle_jumpdata`, … (+4) |
| 1083 | `pool_a Class` | parent | 10 | `construct`, `deconstruct`, `prepare`, `showprogram`, `curtains`, … (+5) |
| 1084 | `pool_b Class` | parent | 11 | `construct`, `deconstruct`, `prepare`, `showprogram`, `splash`, … (+6) |
| 1085 | `AnimSprite Class` | parent | 5 | `construct`, `setData`, `Activate`, `setVisible`, `updateSplashs` |
| 1086 | `BigSplash Class` | parent | 4 | `deconstruct`, `StartUpdateBigSplash`, `HideBigSplash`, `update` |
| 1087 | `FUSE screen Class` | parent | 15 | `construct`, `deconstruct`, `fuseShow_setcamera`, `fuseShow_targetcamera`, `fuseShow_transition`, … (+10) |
| 1088 | `Elevator Door Class` | parent | 3 | `construct`, `setDoorMode`, `updateDoor` |
| 1089 | `Water Ripple Effects Class` | parent | 5 | `construct`, `deconstruct`, `Init`, `NewRipple`, `prepare` |
| 1090 | `Ripple Class` | parent | 5 | `construct`, `define`, `getAvailableRipple`, `setTargetPoint`, `update` |
| 1091 | `poolClouds Class` | parent | 3 | `construct`, `deconstruct`, `prepare` |
| 1092 | `Pelle Cloud Class` | parent | 3 | `prepare`, `update`, `reset` |
| 1093 | `Jumping Pelle Class` | parent | 10 | `deconstruct`, `Init`, `StopRunnig`, `StopJumping`, `UpdatePelle`, … (+5) |
| 1094 | `Pelle Player Class` | parent | 6 | `construct`, `deconstruct`, `initPlayer`, `openHidePlayBackWindow`, `animatePlayBackR`, … (+1) |
| 1095 | `Pelle KeyDown Class` | parent | 3 | `construct`, `deconstruct`, `update` |

### `hh_ig_game_expedition` (16 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 545 | `EXP Arena Class` | parent | 42 | `construct`, `deconstruct`, `prepare`, `keepsRoomCover`, `registerEventProc`, … (+37) |
| 546 | `EXP Engine Class` | parent | 15 | `construct`, `deconstruct`, `Refresh`, `getRelocations`, `installHeightmap`, … (+10) |
| 547 | `EXP Floor Painter Class` | parent | 11 | `construct`, `deconstruct`, `Refresh`, `prepareFloor`, `update`, … (+6) |
| 548 | `EXP GameMessageParser Class` | parent | 31 | `construct`, `deconstruct`, `Refresh`, `decode`, `readByte`, … (+26) |
| 549 | `EXP Player Gameobject Class` | parent | 12 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `getMoveTarget`, … (+7) |
| 550 | `EXP Player Roomobject Class` | parent | 12 | `construct`, `deconstruct`, `isExpeditionPlayer`, `select`, `roomObjectAction`, … (+7) |
| 551 | `EXP World Class` | parent | 9 | `construct`, `deconstruct`, `getSnapshot`, `getPlayer`, `isClimbing`, … (+4) |
| 552 | `EXP Hud Class` | parent | 134 | `construct`, `deconstruct`, `closeHud`, `hideHud`, `Refresh`, … (+129) |
| 553 | `EXP Satchel Class` | parent | 49 | `construct`, `deconstruct`, `hideBar`, `barExists`, `Refresh`, … (+44) |
| 554 | `EXP Npc Request Class` | parent | 13 | `construct`, `define`, `deconstruct`, `getManager`, `ownsDialogue`, … (+8) |
| 555 | `EXP Volley Class` | parent | 22 | `construct`, `deconstruct`, `define`, `getTileTime`, `getVolleyPause`, … (+17) |
| 556 | `EXP Geyser Class` | parent | 9 | `construct`, `deconstruct`, `define`, `getEruptionFrame`, `getBlastFrame`, … (+4) |
| 557 | `EXP Hazard Class` | parent | 13 | `construct`, `deconstruct`, `define`, `getTells`, `getRattleTime`, … (+8) |
| 558 | `EXP Mark Art Class` | parent | 4 | `construct`, `getShapes`, `getTintColour`, `getMark` |
| 559 | `EXP Marks Class` | parent | 16 | `construct`, `deconstruct`, `define`, `update`, `getSnapshot`, … (+11) |
| 560 | `EXP Fishing Spot Class` | parent | 18 | `construct`, `deconstruct`, `define`, `getRippleGap`, `getRippleTime`, … (+13) |

### `hh_cooking` (15 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 168 | `Chef Window Class` | parent | 37 | `construct`, `deconstruct`, `getComponent`, `showChefPanel`, `showChefPanelV2`, … (+32) |
| 169 | `Cooking Component Class` | parent | 152 | `hubEnabled`, `construct`, `deconstruct`, `getInterface`, `getQuickCook`, … (+147) |
| 170 | `Cooking Handler Class` | parent | 61 | `construct`, `deconstruct`, `handle_kitchen_rush_state`, `handle_kitchen_rush_sabotage_state`, `handle_kitchen_rush_order`, … (+56) |
| 171 | `Cooking Interface Class` | parent | 29 | `construct`, `deconstruct`, `getComponent`, `showProductionPanel`, `openWindow`, … (+24) |
| 172 | `Cooking Recipe Book Class` | parent | 91 | `construct`, `deconstruct`, `getComponent`, `showProductionPanel`, `showProductionRecipeDetails`, … (+86) |
| 173 | `Cooking Station Window Class` | parent | 43 | `construct`, `deconstruct`, `getComponent`, `showProductionPanel`, `refreshProductionPanel`, … (+38) |
| 174 | `Cooking Supplier Window Class` | parent | 58 | `construct`, `deconstruct`, `skillEarned`, `askBalance`, `getComponent`, … (+53) |
| 175 | `Kitchen Rush HUD Class` | parent | 36 | `construct`, `deconstruct`, `updateState`, `updateOrder`, `showResult`, … (+31) |
| 176 | `Order Rush HUD Class` | parent | 14 | `construct`, `deconstruct`, `getComponent`, `updateOrderRush`, `endOrderRush`, … (+9) |
| 177 | `Quick Cook Window Class` | parent | 44 | `construct`, `deconstruct`, `getComponent`, `showQuickCookPanel`, `acceptsProductionResult`, … (+39) |
| 178 | `Cookoff Invite Class` | parent | 11 | `construct`, `deconstruct`, `removeFromObjectManager`, `getComponent`, `showInvite`, … (+6) |
| 179 | `Cookoff Minigame Class` | parent | 19 | `construct`, `deconstruct`, `removeFromObjectManager`, `startCookoff`, `openWindow`, … (+14) |
| 180 | `Cooking Buff HUD Class` | parent | 17 | `construct`, `deconstruct`, `getComponent`, `showActiveBuffs`, `showDishBuffApplied`, … (+12) |
| 181 | `Cooking Product Preview Class` | parent | 13 | `construct`, `deconstruct`, `define`, `getPicture`, `flipImage`, … (+8) |
| 182 | `Cooking Customer Job Class` | parent | 156 | `construct`, `deconstruct`, `getComponent`, `recipeCodes`, `recipeStages`, … (+151) |

### `hh_room_ui` (15 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1155 | `Room GUI Class` | parent | 11 | `construct`, `deconstruct`, `getBadgeObject`, `getFxInventory`, `showRoomBar`, … (+6) |
| 1156 | `Room Bar Class` | parent | 20 | `construct`, `deconstruct`, `showRoomBar`, `hideRoomBar`, `applyChatHelpText`, … (+15) |
| 1157 | `Room Info Class` | parent | 15 | `construct`, `deconstruct`, `showRoomInfo`, `hideRoomInfo`, `createInfoWindow`, … (+10) |
| 1158 | `Room Object Displayer Class` | parent | 19 | `construct`, `deconstruct`, `updateBadge`, `createBaseWindows`, `userRemoved`, … (+14) |
| 1159 | `Room Object Window Creator Class` | parent | 22 | `construct`, `deconstruct`, `initWindow`, `createFurnitureWindow`, `createMottoWindow`, … (+17) |
| 1160 | `Tag List Class` | parent | 7 | `construct`, `deconstruct`, `createTagList`, `getTagAt`, `setWidth`, … (+2) |
| 1161 | `Infostand Text Scroller Class` | parent | 8 | `construct`, `deconstruct`, `registerElement`, `centerText`, `checkWindowAndElemExistence`, … (+3) |
| 1162 | `Popup Controller Class` | parent | 11 | `construct`, `deconstruct`, `handleEvent`, `timeoutShow`, `timeoutHide`, … (+6) |
| 1163 | `Navigator Popup Class` | parent | 10 | `construct`, `deconstruct`, `Init`, `show`, `hide`, … (+5) |
| 1164 | `Room Bar Extensions Manager` | parent | 16 | `construct`, `deconstruct`, `define`, `hideExtensions`, `registerInvitation`, … (+11) |
| 1165 | `Invitation Class` | parent | 6 | `construct`, `deconstruct`, `close`, `show`, `align`, … (+1) |
| 1166 | `Instant Friend Request Class` | parent | 6 | `construct`, `deconstruct`, `define`, `show`, `align`, … (+1) |
| 1167 | `FX DropDown Class` | parent | 3 | `mouseDown`, `updateData`, `updateDropImgFX` |
| 1168 | `Effect Inventory Class` | parent | 25 | `construct`, `deconstruct`, `openFxWindow`, `setCatalogLinkVisibility`, `updateListImage`, … (+20) |
| 1169 | `FX List Class` | parent | 8 | `construct`, `deconstruct`, `render`, `getBadgeAt`, `centerImage`, … (+3) |

### `hh_challenges` (14 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 145 | `Challenges Interface Class` | parent | 19 | `construct`, `deconstruct`, `updateNpcProps`, `getNpcConversationManager`, `getNpcStageLines`, … (+14) |
| 146 | `Challenges Component Class` | parent | 9 | `construct`, `deconstruct`, `getPenaltyShootoutHud`, `updatePenaltyShootoutHud`, `updateNPC`, … (+4) |
| 147 | `Challenges Handler Class` | parent | 8 | `construct`, `deconstruct`, `handle_open_minigame`, `handle_update_minigame`, `handle_penalty_shootout_hud`, … (+3) |
| 148 | `Penalty Shootout HUD Class` | parent | 17 | `construct`, `deconstruct`, `penaltyShootoutHudReceived`, `openWindow`, `closeWindow`, … (+12) |
| 149 | `CookingPrep Minigame Class` | parent | 46 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `updateMinigame`, … (+41) |
| 150 | `Wheel Minigame Class` | parent | 19 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `closeWheelWindow`, … (+14) |
| 151 | `Donation Minigame Class` | parent | 23 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `closeWindow`, … (+18) |
| 152 | `WTC Minigame Class` | parent | 16 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `openGameWindow`, … (+11) |
| 153 | `Dishes Minigame Class` | parent | 10 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `closeWindow`, … (+5) |
| 154 | `Suitcases Minigame Class` | parent | 8 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `closeWindow`, … (+3) |
| 155 | `Dices Minigame Class` | parent | 10 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `closeWindow`, … (+5) |
| 156 | `Question Minigame Class` | parent | 7 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `closeWindow`, … (+2) |
| 157 | `Barrels Minigame Class` | parent | 12 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `closeWindow`, … (+7) |
| 158 | `Cleanup Minigame Class` | parent | 17 | `construct`, `deconstruct`, `removeFromObjectManager`, `openMiniGame`, `openHud`, … (+12) |

### `hh_dev` (14 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 183 | `AUTHORING` | movie | 10 | `convertSmallFurniNames`, `convertSmallMemberAlias`, `mergeObjSets`, `convJpChars`, `changename`, … (+5) |
| 184 | `Snabb kommands` | movie | 4 | `gri`, `griv`, `grc`, `mtrack` |
| 185 | `Pets offset fix` | movie | 2 | `puukotaKoiraa`, `petOff` |
| 186 | `billboard testing` | movie | 1 | `testBillboard` |
| 187 | `HahmoEdit Window Thread API` | movie | 1 | `openHahmoEdit` |
| 188 | `hh_dev_movie_16` | movie | 2 | `parse_ValidPartPropList_To_Figure_ids`, `createFigurePartIds` |
| 189 | `convertOldFigure` | movie | 1 | `convertOldFigure` |
| 190 | `ParseFigureData` | movie | 1 | `ParseFigureData` |
| 191 | `hh_dev_movie_19` | movie | 1 | `createFigurePartIdsOLD` |
| 192 | `Snabb kommands2` | movie | 1 | `setCornerRegPoints` |
| 193 | `CPetCtrl` | parent | 4 | `construct`, `deconstruct`, `executeCmd`, `eventProc` |
| 194 | `CPeeloView` | parent | 5 | `construct`, `deconstruct`, `getInfo`, `setInfo`, `eventProc` |
| 195 | `hahmoedit Class` | parent | 15 | `new`, `deconstruct`, `showHideHahmoEdit`, `changeHahmoEditWindowView`, `reset`, … (+10) |
| 196 | `Base64 Class` | parent | 6 | `construct`, `deconstruct`, `encode`, `decode`, `encodeBlock`, … (+1) |

### `hh_ig_game_duck` (14 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 531 | `DR Arena Class` | parent | 21 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `update`, … (+16) |
| 532 | `DR Duck Gameobject Class` | parent | 8 | `construct`, `deconstruct`, `define`, `update`, `executeGameObjectEvent`, … (+3) |
| 533 | `DR Engine Class` | parent | 10 | `construct`, `deconstruct`, `Refresh`, `getDuckObjectId`, `getObjectId`, … (+5) |
| 534 | `DR GameMessageParser Class` | parent | 18 | `construct`, `deconstruct`, `Refresh`, `handle_gamereset`, `handle_fullgamestatus`, … (+13) |
| 535 | `DR Player Gameobject Class` | parent | 10 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `getMoveTarget`, … (+5) |
| 536 | `DR World Class` | parent | 27 | `construct`, `deconstruct`, `resetState`, `Refresh`, `storeSnapshot`, … (+22) |
| 537 | `DR Duck Roomobject Class` | parent | 14 | `construct`, `deconstruct`, `define`, `setGolden`, `update`, … (+9) |
| 538 | `DR Hud Class` | parent | 24 | `construct`, `deconstruct`, `Refresh`, `showHud`, `paintScoreBoxes`, … (+19) |
| 539 | `DR Player Roomobject Class` | parent | 11 | `construct`, `deconstruct`, `roomObjectAction`, `update`, `refreshStack`, … (+6) |
| 540 | `DR Soundmanager Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `playGameSound` |
| 541 | `DR Splash Effect Class` | parent | 15 | `construct`, `deconstruct`, `Refresh`, `getGeometry`, `startFlight`, … (+10) |
| 542 | `DR Guide Class` | parent | 19 | `construct`, `deconstruct`, `update`, `getGeometry`, `readMargin`, … (+14) |
| 543 | `DR Duck Art Class` | parent | 13 | `construct`, `deconstruct`, `duckAssetCallback`, `readLevelDuckClass`, `getDuckClass`, … (+8) |
| 544 | `DR Bottombar Class` | parent | 6 | `construct`, `deconstruct`, `Refresh`, `replaceRoomBar`, `updateRoomBarFigure`, … (+1) |

### `hh_ig_game_olympus` (14 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 567 | `OL Arena Class` | parent | 23 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `update`, … (+18) |
| 568 | `OL Effects Class` | parent | 18 | `construct`, `deconstruct`, `Refresh`, `getGeometry`, `getWorld`, … (+13) |
| 569 | `OL Engine Class` | parent | 10 | `construct`, `deconstruct`, `Refresh`, `applySnapshot`, `applyBeasts`, … (+5) |
| 570 | `OL GameMessageParser Class` | parent | 21 | `construct`, `deconstruct`, `Refresh`, `handle_gamereset`, `handle_fullgamestatus`, … (+16) |
| 571 | `OL Guide Class` | parent | 4 | `construct`, `deconstruct`, `update`, `autoShowRules` |
| 572 | `OL Hazards Class` | parent | 11 | `construct`, `deconstruct`, `Refresh`, `getGeometry`, `getWorld`, … (+6) |
| 573 | `OL Hud Class` | parent | 22 | `construct`, `deconstruct`, `Refresh`, `showHud`, `openHudWindow`, … (+17) |
| 574 | `OL Player Gameobject Class` | parent | 13 | `construct`, `deconstruct`, `define`, `seatFor`, `placeRoomObject`, … (+8) |
| 575 | `OL Player Roomobject Class` | parent | 12 | `construct`, `deconstruct`, `roomObjectAction`, `update`, `getOverlay`, … (+7) |
| 576 | `OL Soundmanager Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `stopUpdates`, `getWorld`, … (+3) |
| 577 | `OL World Class` | parent | 42 | `construct`, `deconstruct`, `resetState`, `Refresh`, `storeSnapshot`, … (+37) |
| 578 | `OL Bottombar Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `ownsBar`, `replaceRoomBar`, … (+3) |
| 579 | `OL Beast Gameobject Class` | parent | 11 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `stateOf`, … (+6) |
| 580 | `OL Beast Roomobject Class` | parent | 7 | `construct`, `deconstruct`, `roomObjectAction`, `update`, `placeOverlays`, … (+2) |

### `hh_human` (13 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 352 | `Human Class EX` | parent | 106 | `construct`, `deconstruct`, `define`, `changeFigureAndData`, `setup`, … (+101) |
| 353 | `Swimmer Class EX` | parent | 17 | `define`, `changeFigureAndData`, `getPelleFigure`, `getFigure`, `isSwimming`, … (+12) |
| 354 | `Bot Object Class` | parent | 4 | `getInfo`, `action_taked`, `action_gived`, `getClass` |
| 355 | `Bodypart Class EX` | parent | 35 | `construct`, `clearGraphics`, `resetMemberCache`, `define`, `setAnimations`, … (+30) |
| 356 | `Swimpart Class EX` | parent | 6 | `define`, `update`, `render`, `defineInk`, `setUnderWater`, … (+1) |
| 357 | `Figure Data Class` | parent | 20 | `construct`, `deconstruct`, `reset`, `parseData`, `getColor`, … (+15) |
| 358 | `Figure System Class` | parent | 21 | `construct`, `deconstruct`, `setProfiling`, `define`, `isLegacyFigureData`, … (+16) |
| 359 | `Figure Preview Class` | parent | 5 | `createTemplateHuman`, `getHumanPartImg`, `createHumanPartPreview`, `createTemplateFigure`, `feedHumanPreview` |
| 360 | `Human Template Class` | parent | 7 | `deconstruct`, `define`, `getMember`, `resetTemplateHuman`, `simulateUpdate`, … (+2) |
| 361 | `Respect Flash Effect Class` | parent | 6 | `construct`, `deconstruct`, `removeFromObjectManager`, `defineWithSprite`, `define`, … (+1) |
| 362 | `Avatar Effect Manager` | parent | 16 | `construct`, `deconstruct`, `getCurrentEffectState`, `constructEffect`, `updateEffects`, … (+11) |
| 363 | `Avatar Effect Class` | parent | 23 | `construct`, `deconstruct`, `define`, `getEffectDirOffset`, `getEffectSizeParams`, … (+18) |
| 364 | `Human Action Priority Processor Class` | parent | 8 | `construct`, `isPriorityTo`, `setHumanObject`, `processAction`, `addToCurrentActions`, … (+3) |

### `hh_ig_game_agility` (13 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 485 | `AG Arena Class` | parent | 16 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `update`, … (+11) |
| 486 | `AG Bottombar Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `ownsBar`, `replaceRoomBar`, … (+3) |
| 487 | `AG Engine Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `applySnapshot`, `applyPlayers`, … (+3) |
| 488 | `AG GameMessageParser Class` | parent | 20 | `construct`, `deconstruct`, `Refresh`, `handle_gamereset`, `handle_fullgamestatus`, … (+15) |
| 489 | `AG Guide Class` | parent | 4 | `construct`, `deconstruct`, `update`, `autoShowRules` |
| 490 | `AG Hud Class` | parent | 17 | `construct`, `deconstruct`, `Refresh`, `showHud`, `openHudWindow`, … (+12) |
| 491 | `AG Lanes Class` | parent | 12 | `construct`, `deconstruct`, `Refresh`, `getGeometry`, `getWorld`, … (+7) |
| 492 | `AG Player Gameobject Class` | parent | 8 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `placeRoomObject`, … (+3) |
| 493 | `AG Player Roomobject Class` | parent | 6 | `construct`, `deconstruct`, `roomObjectAction`, `update`, `render`, … (+1) |
| 494 | `AG Racer Gameobject Class` | parent | 8 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `tellRoomObject`, … (+3) |
| 495 | `AG Racer Roomobject Class` | parent | 9 | `construct`, `deconstruct`, `roomObjectAction`, `getWorld`, `update`, … (+4) |
| 496 | `AG Soundmanager Class` | parent | 8 | `construct`, `deconstruct`, `resetState`, `Refresh`, `stopUpdates`, … (+3) |
| 497 | `AG World Class` | parent | 55 | `construct`, `deconstruct`, `resetState`, `Refresh`, `storeSnapshot`, … (+50) |

### `hh_ig_game_outbreak` (13 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 581 | `OB Arena Class` | parent | 22 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `update`, … (+17) |
| 582 | `OB Pickup Gameobject Class` | parent | 7 | `construct`, `deconstruct`, `define`, `update`, `executeGameObjectEvent`, … (+2) |
| 583 | `OB Engine Class` | parent | 11 | `construct`, `deconstruct`, `Refresh`, `getPickupObjectId`, `pickupRow`, … (+6) |
| 584 | `OB GameMessageParser Class` | parent | 20 | `construct`, `deconstruct`, `Refresh`, `handle_gamereset`, `handle_fullgamestatus`, … (+15) |
| 585 | `OB Player Gameobject Class` | parent | 10 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `getMoveTarget`, … (+5) |
| 586 | `OB World Class` | parent | 39 | `construct`, `deconstruct`, `resetState`, `Refresh`, `storeSnapshot`, … (+34) |
| 587 | `OB Pickup Roomobject Class` | parent | 8 | `construct`, `deconstruct`, `define`, `setKind`, `memberPrefix`, … (+3) |
| 588 | `OB Hud Class` | parent | 26 | `construct`, `deconstruct`, `Refresh`, `showHud`, `teamLeft`, … (+21) |
| 589 | `OB Player Roomobject Class` | parent | 15 | `construct`, `deconstruct`, `roomObjectAction`, `update`, `applyZombie`, … (+10) |
| 590 | `OB Soundmanager Class` | parent | 4 | `construct`, `deconstruct`, `Refresh`, `playGameSound` |
| 591 | `OB Sneeze Effect Class` | parent | 20 | `construct`, `deconstruct`, `Refresh`, `getGeometry`, `getWorld`, … (+15) |
| 592 | `OB Guide Class` | parent | 11 | `construct`, `deconstruct`, `update`, `getGeometry`, `placeStations`, … (+6) |
| 593 | `OB Bottombar Class` | parent | 6 | `construct`, `deconstruct`, `Refresh`, `replaceRoomBar`, `updateRoomBarFigure`, … (+1) |

### `hh_paalu` (13 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 685 | `Paalu Interface Class` | parent | 12 | `construct`, `deconstruct`, `prepare`, `start`, `stop`, … (+7) |
| 686 | `Paalu Component Class` | parent | 8 | `construct`, `deconstruct`, `prepareGame`, `startGame`, `updateGame`, … (+3) |
| 687 | `Paalu Handler Class` | parent | 10 | `construct`, `deconstruct`, `handle_pt_prepare`, `handle_pt_start`, `handle_pt_status`, … (+5) |
| 688 | `Paalu Player Class` | parent | 11 | `construct`, `deconstruct`, `define`, `reset`, `prepare`, … (+6) |
| 689 | `Paalu Player - Head` | parent | 4 | `define`, `status`, `prepare`, `render` |
| 690 | `Paalu Player - Torso` | parent | 4 | `define`, `status`, `prepare`, `render` |
| 691 | `Paalu Player - Hand` | parent | 4 | `define`, `status`, `prepare`, `render` |
| 692 | `Paalu Player - Hit` | parent | 7 | `construct`, `deconstruct`, `define`, `reset`, `prepare`, … (+2) |
| 693 | `Paalu Player - Splash` | parent | 6 | `construct`, `deconstruct`, `define`, `reset`, `splash`, … (+1) |
| 694 | `Peelo Counter Class` | parent | 4 | `construct`, `deconstruct`, `start`, `update` |
| 695 | `Peelo Paalu Class` | parent | 4 | `prepare`, `bob`, `select`, `standingOn` |
| 696 | `Left Paalu Class` | parent | 2 | `construct`, `select` |
| 697 | `Right Paalu Class` | parent | 2 | `construct`, `select` |

### `hh_friend_list` (12 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 266 | `Friend List Interface Class` | parent | 39 | `construct`, `deconstruct`, `createFriendList`, `openFriendList`, `closeFriendList`, … (+34) |
| 267 | `Friend List Component Class` | parent | 34 | `construct`, `deconstruct`, `setFriendListInited`, `isFriendListInited`, `populateCategoryData`, … (+29) |
| 268 | `Friend List Handler Class` | parent | 20 | `construct`, `deconstruct`, `clearCatAliases`, `getSlotCatAlias`, `removeUnusedCategories`, … (+15) |
| 269 | `Friend List Container` | parent | 14 | `construct`, `deconstruct`, `populateCategoryData`, `populateFriendData`, `setListLimit`, … (+9) |
| 270 | `Friend Request List Container` | parent | 6 | `construct`, `deconstruct`, `addRequest`, `updateRequest`, `getRequestByUserID`, … (+1) |
| 271 | `Friend List View Base` | parent | 10 | `construct`, `hasQueue`, `update`, `renderListImage`, `needsRender`, … (+5) |
| 272 | `Friend List Actions Base` | parent | 9 | `isFriendselected`, `selectFriend`, `deselectFriend`, `getSelectedFriends`, `addFriend`, … (+4) |
| 273 | `Friend Online List View` | parent | 8 | `construct`, `deconstruct`, `setListData`, `renderFriendItem`, `renderListImage`, … (+3) |
| 274 | `Friend Offline List View` | parent | 8 | `construct`, `deconstruct`, `setListData`, `renderFriendItem`, `renderListImage`, … (+3) |
| 275 | `Friend Request List View` | parent | 10 | `construct`, `deconstruct`, `setListData`, `cleanUp`, `addRequest`, … (+5) |
| 276 | `Friend Search Results View` | parent | 11 | `construct`, `deconstruct`, `setListData`, `renderFriendItem`, `renderListImageFriends`, … (+6) |
| 277 | `Friend Infobox Class` | parent | 10 | `construct`, `deconstruct`, `showInfoPopup`, `removeInfoPopup`, `createDetailsBubble`, … (+5) |

### `hh_interface` (12 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 651 | `Piece Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 652 | `Button Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 653 | `Dropmenu Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 654 | `Text Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 655 | `Image Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 656 | `Cursor Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |
| 657 | `Dialog Handler Class` | parent | 6 | `construct`, `deconstruct`, `handle_get_pending_response`, `handle_pending_CFHs_deleted`, `handle_cfh_sending_response`, … (+1) |
| 658 | `Dialog Thread Class` | parent | 45 | `construct`, `deconstruct`, `countHelpChoices`, `ShowAlert`, `inkWords`, … (+40) |
| 659 | `Pickall Class` | parent | 12 | `construct`, `openPickall`, `setDefaultTexts`, `describe`, `closePickall`, … (+7) |
| 660 | `Challenge Manager Class` | parent | 56 | `construct`, `deconstruct`, `showHideChallengeWindow`, `resetChallengeWindowState`, `closeChallengeWindow`, … (+51) |
| 661 | `Remote Member Manager Class` | parent | 11 | `construct`, `deconstruct`, `miss`, `familyOf`, `albumUrl`, … (+6) |
| 662 | `Window Night Class` | parent | 44 | `construct`, `isReady`, `isInPreferences`, `isDark`, `isChosen`, … (+39) |

### `hh_soundmachine` (12 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1261 | `SoundMachine Interface Class` | parent | 53 | `construct`, `deconstruct`, `showSelectAction`, `showPlaylist`, `showSoundMachine`, … (+48) |
| 1262 | `SoundMachine Component Class` | parent | 98 | `construct`, `deconstruct`, `reset`, `resetJukebox`, `initializeEdit`, … (+93) |
| 1263 | `SoundMachine Handler Class` | parent | 20 | `construct`, `deconstruct`, `handle_song_info`, `handle_machine_sound_packages`, `handle_user_sound_packages`, … (+15) |
| 1264 | `Sound Machine Instance` | parent | 18 | `construct`, `deconstruct`, `Initialize`, `playSong`, `stopSong`, … (+13) |
| 1265 | `Song TimeLine Class` | parent | 31 | `construct`, `deconstruct`, `resetChanged`, `reset`, `updateSongID`, … (+26) |
| 1266 | `SongList Manager Class` | parent | 42 | `construct`, `deconstruct`, `addPlaylistSong`, `insertPlaylistSong`, `removePlaylistSong`, … (+37) |
| 1267 | `Jukebox Manager Class` | parent | 18 | `construct`, `deconstruct`, `setOwner`, `getOwner`, `renderDiskList`, … (+13) |
| 1268 | `Song Controller Class` | parent | 14 | `construct`, `deconstruct`, `preloadSounds`, `getSampleLoadingStatus`, `getSampleLength`, … (+9) |
| 1269 | `Song Player Class` | parent | 31 | `construct`, `deconstruct`, `startSong`, `stopSong`, `initPlaylist`, … (+26) |
| 1270 | `Furniture Sound Machine Class` | parent | 6 | `setID`, `deconstruct`, `define`, `select`, `changeState`, … (+1) |
| 1271 | `Furniture Song Disk Class` | parent | 6 | `construct`, `deconstruct`, `define`, `getInfo`, `select`, … (+1) |
| 1272 | `Furniture Jukebox Class` | parent | 6 | `setID`, `deconstruct`, `define`, `select`, `getInfo`, … (+1) |

### `hh_entry` (11 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 201 | `Entry Interface Class` | parent | 28 | `construct`, `deconstruct`, `showHotel`, `hideHotel`, `showEntryBar`, … (+23) |
| 202 | `Entry Component Class` | parent | 6 | `construct`, `deconstruct`, `enterEntry`, `leaveEntry`, `getState`, … (+1) |
| 203 | `Login Interface Class` | parent | 49 | `construct`, `deconstruct`, `showLogin`, `showRememberedEmail`, `centreRememberTick`, … (+44) |
| 204 | `Login Component Class` | parent | 72 | `construct`, `startPollingEventEligibility`, `askForSnapNotice`, `sendPollEventEligibility`, `requestAccountStanding`, … (+67) |
| 205 | `Login Handler Class` | parent | 45 | `getCryptoXtra`, `resetCryptoState`, `construct`, `deconstruct`, `cryptoLog`, … (+40) |
| 206 | `Tutorial System Class` | parent | 22 | `construct`, `checkTutorialNeeded`, `deconstruct`, `onUserLogin`, `setupTutorialBar`, … (+17) |
| 207 | `Steam Link Class` | parent | 13 | `construct`, `checkSteamLinkOffer`, `deconstruct`, `startSteamLink`, `showLinkAccountToSteam`, … (+8) |
| 208 | `Sign In Methods Class` | parent | 34 | `construct`, `deconstruct`, `clearState`, `reset`, `userLogin`, … (+29) |
| 209 | `Sign In Methods Window Class` | parent | 39 | `construct`, `deconstruct`, `clear`, `methods`, `state`, … (+34) |
| 210 | `Password Reset Class` | parent | 45 | `construct`, `deconstruct`, `clear`, `clearError`, `getState`, … (+40) |
| 211 | `Push Manager Class` | parent | 32 | `construct`, `deconstruct`, `clearSession`, `available`, `connection`, … (+27) |

### `hh_expeditions` (10 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 232 | `Expedition Interface Class` | parent | 3 | `construct`, `deconstruct`, `closeAllWindows` |
| 233 | `Expedition Component Class` | parent | 2 | `construct`, `deconstruct` |
| 234 | `Expedition Handler Class` | parent | 3 | `construct`, `deconstruct`, `regMsgList` |
| 235 | `Cooking Product Preview Class` | parent | 13 | `construct`, `deconstruct`, `define`, `getPicture`, `flipImage`, … (+8) |
| 236 | `Toby Expedition Creature Base Class` | parent | 24 | `construct`, `define`, `deconstruct`, `updateStuffdata`, `update`, … (+19) |
| 237 | `Toby Expedition Firebug Class` | parent | 12 | `construct`, `define`, `deconstruct`, `updateStuffdata`, `update`, … (+7) |
| 238 | `Toby Expedition Fog Monster Class` | parent | 5 | `buildCreatureMemberCache`, `resolveCreatureArtDirection`, `getCreatureFrameCount`, `getCreatureMemberName`, `configureCreatureLayer` |
| 239 | `Toby Expedition Cat Class` | parent | 11 | `construct`, `define`, `deconstruct`, `update`, `buildCreatureMemberCache`, … (+6) |
| 240 | `Toby Expedition Golem Class` | parent | 4 | `buildCreatureMemberCache`, `resolveCreatureArtDirection`, `getCreatureFrameCount`, `getCreatureMemberName` |
| 241 | `Toby Expedition Mummy Class` | parent | 4 | `buildCreatureMemberCache`, `resolveCreatureArtDirection`, `getCreatureFrameCount`, `getCreatureMemberName` |

### `hh_messenger` (10 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 667 | `Messenger Interface Class` | parent | 59 | `construct`, `deconstruct`, `layOutBuddyList`, `sectionTitle`, `sectionCounts`, … (+54) |
| 668 | `Messenger Component Class` | parent | 137 | `construct`, `deconstruct`, `showMessenger`, `hideMessenger`, `showHideMessenger`, … (+132) |
| 669 | `Messenger Handler Class` | parent | 46 | `construct`, `deconstruct`, `handle_ok`, `handle_messenger_init`, `handle_messenger_init_chunked`, … (+41) |
| 670 | `Friend Request Renderer Class` | parent | 17 | `construct`, `deconstruct`, `define`, `unfinishedSelectionExists`, `showNextPage`, … (+12) |
| 671 | `Draw Friend Class` | parent | 11 | `construct`, `define`, `update`, `select`, `unselect`, … (+6) |
| 672 | `Buddy Massremove Class` | parent | 26 | `construct`, `deconstruct`, `openRemoveWindow`, `confirmationReceived`, `removeUnnecessaryFromBuddylist`, … (+21) |
| 673 | `Stats Interface Class` | parent | 16 | `construct`, `deconstruct`, `initializeMockData`, `initializeStatsView`, `checkScrollPosition`, … (+11) |
| 674 | `Draw Stat Section Class` | parent | 16 | `construct`, `define`, `update`, `render`, `renderTitle`, … (+11) |
| 675 | `Draw Notification Class` | parent | 15 | `construct`, `define`, `calculateHeight`, `getContentLines`, `render`, … (+10) |
| 676 | `Notification Interface Class` | parent | 24 | `construct`, `deconstruct`, `addBulletinNotification`, `getNextID`, `getNotificationCount`, … (+19) |

### `hh_room_terrace` (10 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1137 | `md_a Class` | parent | 7 | `construct`, `deconstruct`, `prepareRoom`, `showprogram`, `curtains`, … (+2) |
| 1138 | `FUSE screen Class` | parent | 17 | `construct`, `deconstruct`, `activatePaaluPlayer`, `deActivatePaaluPlayer`, `fuseShow_setcamera`, … (+12) |
| 1139 | `Mountain Clouds Class` | parent | 3 | `construct`, `deconstruct`, `prepare` |
| 1140 | `Single Cloud Class` | parent | 3 | `prepare`, `update`, `reset` |
| 1141 | `Water Ripple Effects Class` | parent | 5 | `construct`, `deconstruct`, `Init`, `NewRipple`, `prepare` |
| 1142 | `Pool Ripple Class` | parent | 5 | `construct`, `define`, `getAvailableRipple`, `setTargetPoint`, `update` |
| 1143 | `AnimSprite Class` | parent | 5 | `construct`, `setData`, `Activate`, `setVisible`, `updateSplashs` |
| 1144 | `Mountain Interface Class` | parent | 14 | `construct`, `deconstruct`, `openPukukoppi`, `closePukukoppi`, `openTicketWindow`, … (+9) |
| 1145 | `Mountain Component Class` | parent | 1 | `construct` |
| 1146 | `Mountain Handler Class` | parent | 6 | `construct`, `deconsturct`, `handle_open_uimakoppi`, `handle_close_uimakoppi`, `handle_md_exit`, … (+1) |

### `hh_ig_game_construction` (9 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 522 | `CNS Arena Class` | parent | 26 | `construct`, `deconstruct`, `prepare`, `registerEventProc`, `getSystem`, … (+21) |
| 523 | `CNS GameMessageParser Class` | parent | 14 | `construct`, `deconstruct`, `Refresh`, `decode`, `merge`, … (+9) |
| 524 | `CNS World Class` | parent | 8 | `construct`, `deconstruct`, `getSnapshot`, `getPlayer`, `getPiece`, … (+3) |
| 525 | `CNS Engine Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `installHeightmap`, `updatePlayers`, … (+3) |
| 526 | `CNS Player Gameobject Class` | parent | 8 | `construct`, `deconstruct`, `define`, `executeGameObjectEvent`, `updateRoomObject`, … (+3) |
| 527 | `CNS Room Painter Class` | parent | 11 | `construct`, `deconstruct`, `Refresh`, `paint`, `plan`, … (+6) |
| 528 | `CNS Broken Look Class` | parent | 13 | `construct`, `deconstruct`, `Refresh`, `update`, `startSparkle`, … (+8) |
| 529 | `CNS Brief Class` | parent | 13 | `construct`, `deconstruct`, `makeWriter`, `hideBrief`, `Refresh`, … (+8) |
| 530 | `CNS Tray Class` | parent | 24 | `construct`, `deconstruct`, `hideBar`, `barExists`, `Refresh`, … (+19) |

### `hh_navigator` (8 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 677 | `Navigator Window Interface Class` | parent | 97 | `construct`, `deconstruct`, `getNaviView`, `getProperty`, `setProperty`, … (+92) |
| 678 | `Navigator Roomlist Interface Class` | parent | 51 | `construct`, `deconstruct`, `showRolesButton`, `heardEveryoneRole`, `showSpaceNodeUsers`, … (+46) |
| 679 | `Navigator Component Class` | parent | 162 | `construct`, `deconstruct`, `showNavigator`, `hideNavigator`, `showhidenavigator`, … (+157) |
| 680 | `Navigator Handler Class` | parent | 46 | `construct`, `deconstruct`, `handle_flatinfo`, `handle_users_banned_from_room`, `handle_flat_results`, … (+41) |
| 681 | `Navigator Info Broker Class` | parent | 6 | `construct`, `deconstruct`, `requestRoomData`, `processNavigatorData`, `processNavigatorDataFailure`, … (+1) |
| 682 | `Navigator Wing Interface Class` | parent | 78 | `construct`, `tone`, `followNight`, `nightChanged`, `showAlertWords`, … (+73) |
| 683 | `Navigator Window Interface Class_OLD` | parent | 72 | `construct`, `deconstruct`, `getNaviView`, `getProperty`, `setProperty`, … (+67) |
| 684 | `Navigator Explore Class` | parent | 50 | `construct`, `followNight`, `deconstruct`, `watch`, `askAboutFriends`, … (+45) |

### `hh_bulletin` (7 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 117 | `Bulletin Interface Class` | parent | 38 | `construct`, `deconstruct`, `startClockTimer`, `updateClock`, `renderServerTime`, … (+33) |
| 118 | `Bulletin Component Class` | parent | 23 | `construct`, `coverCheckCard`, `deconstruct`, `destroyHobbaNotifications`, `getCurrentServerTime`, … (+18) |
| 119 | `Bulletin Handler Class` | parent | 12 | `construct`, `deconstruct`, `handle_calendar_events`, `handle_bulletin_notification`, `handle_shutter_showdown_notice`, … (+7) |
| 120 | `Bulletin Notification Manager` | parent | 61 | `construct`, `deconstruct`, `setRightMargin`, `usesSocial`, `cardDepth`, … (+56) |
| 121 | `Badge Delivery Class` | parent | 16 | `construct`, `deconstruct`, `define`, `lights`, `yearAt`, … (+11) |
| 122 | `Friend Scene Class` | parent | 6 | `construct`, `memberFor`, `pickPlace`, `ownFigure`, `friendFigure`, … (+1) |
| 123 | `Friend News Class` | parent | 16 | `construct`, `deconstruct`, `forget`, `finish`, `arrived`, … (+11) |

### `hh_entry_init` (7 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 219 | `HugeInt15` | parent | 28 | `new`, `neg`, `assign`, `copyFrom`, `trim`, … (+23) |
| 220 | `Login Interface Class` | parent | 10 | `construct`, `deconstruct`, `showLogin`, `hideLogin`, `showDisconnect`, … (+5) |
| 221 | `Login Component Class` | parent | 16 | `construct`, `deconstruct`, `initA`, `initB`, `sendLogin`, … (+11) |
| 222 | `Login Handler Class` | parent | 31 | `construct`, `deconstruct`, `handleDisconnect`, `handleHello`, `handleSessionParameters`, … (+26) |
| 223 | `Opening Hours Interface Class` | parent | 15 | `construct`, `deconstruct`, `hideAll`, `showHotelClosingAlert`, `showHotelClosingNotice`, … (+10) |
| 224 | `Opening Hours Component Class` | parent | 8 | `construct`, `deconstruct`, `getHotelClosingStatus`, `getHotelAvailabilityStatus`, `getHotelClosedDisconnectStatus`, … (+3) |
| 225 | `Opening Hours Handler Class` | parent | 8 | `construct`, `deconstruct`, `handleAvailabilityStatus`, `handleInfoHotelClosing`, `handleInfoHotelClosed`, … (+3) |

### `hh_construction` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 162 | `Construction Minigame Class` | parent | 27 | `construct`, `deconstruct`, `seedText`, `startMinigame`, `cancelMinigame`, … (+22) |
| 163 | `Construction Nail Game Class` | parent | 53 | `construct`, `deconstruct`, `start`, `clampSpec`, `renderBase`, … (+48) |
| 164 | `Construction Screw Game Class` | parent | 36 | `construct`, `deconstruct`, `start`, `startAssembly`, `startDriver`, … (+31) |
| 165 | `Construction Component Class` | parent | 30 | `construct`, `deconstruct`, `getBoard`, `getWorkshop`, `getMaterials`, … (+25) |
| 166 | `Construction Handler Class` | parent | 24 | `construct`, `deconstruct`, `handle_construction_crew`, `handle_island_work`, `sendIslandWork`, … (+19) |
| 167 | `Construction Interface Class` | parent | 67 | `construct`, `deconstruct`, `openBoard`, `openTab`, `isOpen`, … (+62) |

### `hh_games` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 320 | `Games Interface Class` | parent | 66 | `construct`, `deconstruct`, `closeGame`, `openGameWindow`, `ChangeWindowView`, … (+61) |
| 321 | `Games Component Class` | parent | 31 | `construct`, `deconstruct`, `sendGameOpen`, `isGlobalBoard`, `sendGameClose`, … (+26) |
| 322 | `Games Handler Class` | parent | 6 | `construct`, `deconstruct`, `handle_opengameboard`, `handle_closegameboard`, `handle_itemmsg`, … (+1) |
| 323 | `Chess Placer Class` | parent | 4 | `Init`, `deconstruct`, `eventProcChessPlacer`, `update` |
| 324 | `BattleShip Placer Class` | parent | 9 | `Init`, `deconstruct`, `eventProcShipPlacer`, `getNextShip`, `setShipMember`, … (+4) |
| 325 | `BattleShip Placer Class` | parent | 9 | `Init`, `deconstruct`, `eventProcShipPlacer`, `getNextShip`, `setShipMember`, … (+4) |

### `hh_ig_game_food` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 561 | `FF Arena Class` | parent | 15 | `construct`, `deconstruct`, `prepare`, `getWorld`, `update`, … (+10) |
| 562 | `FF Engine Class` | parent | 2 | `construct`, `Refresh` |
| 563 | `FF GameMessageParser Class` | parent | 9 | `construct`, `Refresh`, `parse_snapshot`, `readRow`, `readRows`, … (+4) |
| 564 | `FF Scene Class` | parent | 50 | `construct`, `deconstruct`, `addWriter`, `setTexts`, `resizeViewport`, … (+45) |
| 565 | `FF World Class` | parent | 26 | `construct`, `Refresh`, `storeSnapshot`, `stampNews`, `findEntry`, … (+21) |
| 566 | `FF Bottombar Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `replaceRoomBar`, `bindToolbar`, … (+3) |

### `hh_ig_game_pod` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 594 | `PR Arena Class` | parent | 13 | `construct`, `deconstruct`, `prepare`, `getWorld`, `update`, … (+8) |
| 595 | `PR Engine Class` | parent | 2 | `construct`, `Refresh` |
| 596 | `PR GameMessageParser Class` | parent | 7 | `construct`, `Refresh`, `parse_snapshot`, `parse_tail`, `readInt`, … (+2) |
| 597 | `PR Scene Class` | parent | 44 | `construct`, `deconstruct`, `project`, `viewOrigin`, `ground`, … (+39) |
| 598 | `PR World Class` | parent | 11 | `construct`, `Refresh`, `storeSnapshot`, `getSnapshot`, `getPlayer`, … (+6) |
| 599 | `PR Bottombar Class` | parent | 8 | `construct`, `deconstruct`, `Refresh`, `replaceRoomBar`, `bindToolbar`, … (+3) |

### `hh_photo` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 703 | `Photo Interface Class` | parent | 26 | `construct`, `deconstruct`, `openSnapCamera`, `open`, `close`, … (+21) |
| 704 | `Photo Component Class` | parent | 15 | `construct`, `deconstruct`, `storePicture`, `storeSnapPicture`, `binaryDataStored`, … (+10) |
| 705 | `Photo Handler Class` | parent | 7 | `construct`, `deconstruct`, `handle_ok`, `handle_mus_ping`, `handle_film`, … (+2) |
| 706 | `Photo Item Class` | parent | 1 | `select` |
| 707 | `ORIGNIAL Photo Interface Class` | parent | 22 | `construct`, `deconstruct`, `open`, `openSnapCamera`, `close`, … (+17) |
| 708 | `ORIGINAL Photo Component Class` | parent | 14 | `construct`, `deconstruct`, `storePicture`, `storeSnapPicture`, `binaryDataStored`, … (+9) |

### `hh_purse` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 712 | `Purse Interface Class` | parent | 51 | `construct`, `setCreditSelection`, `updateCreditSelection`, `toggleCreditsUseWeb`, `updateCreditsUseWebCheckbox`, … (+46) |
| 713 | `Purse Component Class` | parent | 9 | `construct`, `deconstruct`, `sendVoucherCode`, `showPurse`, `hidePurse`, … (+4) |
| 714 | `Purse Handler Class` | parent | 22 | `construct`, `deconstruct`, `handle_core_currency_balances`, `handle_purse`, `handle_tickets`, … (+17) |
| 715 | `Purse Fly Class` | parent | 3 | `define`, `animateFly`, `hideFlies` |
| 716 | `Currency Exchange Class` | parent | 29 | `construct`, `deconstruct`, `closeObject`, `setStaticText`, `handleCreditsBalanceUpdate`, … (+24) |
| 717 | `Apple Store Class` | parent | 24 | `construct`, `deconstruct`, `getXtra`, `sendToServer`, `onUserLogin`, … (+19) |

### `hh_registrat` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 723 | `Registration Interface Class` | parent | 170 | `construct`, `joinFigureWindow`, `isFigureNight`, `figureColour`, `figurePicture`, … (+165) |
| 724 | `Registration Component Class` | parent | 62 | `construct`, `deconstruct`, `getTitlesManager`, `openTitlesSelectorWindow`, `updateOwnTitle`, … (+57) |
| 725 | `Registration Handler Class` | parent | 38 | `construct`, `deconstruct`, `handle_ok`, `handle_session_parameters`, `handle_login_ok`, … (+33) |
| 726 | `Ignore List Class` | parent | 27 | `construct`, `deconstruct`, `hasRequestedIgnoreList`, `initIgnoreList`, `getIgnoreStatus`, … (+22) |
| 727 | `My Looks Class` | parent | 75 | `construct`, `deconstruct`, `regMsgList`, `send`, `endWait`, … (+70) |
| 728 | `Titles Manager Class` | parent | 32 | `construct`, `deconstruct`, `openTitlesSelectorWindow`, `beginEditor`, `endEditor`, … (+27) |

### `hh_room_floorlobbies` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1027 | `floorlobby_a Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1028 | `floorlobby_b Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1029 | `floorlobby_c Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1030 | `Floor Bubble Bottom Class` | parent | 3 | `define`, `replace`, `update` |
| 1031 | `Floor Bubble Top Class` | parent | 3 | `define`, `replace`, `update` |
| 1032 | `Floor Bubble Win Class` | parent | 3 | `define`, `replace`, `update` |

### `hh_room_neopia` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1044 | `Neopia Component Class` | parent | 8 | `construct`, `deconstruct`, `updateStoreItems`, `updateTokenBalance`, `getTokenBalance`, … (+3) |
| 1045 | `Neopia Handler Class` | parent | 5 | `construct`, `deconstruct`, `handle_neopia_tokens`, `handle_neopia_store_products`, `regMsgList` |
| 1046 | `Neopia Interface Class` | parent | 23 | `construct`, `deconstruct`, `openNeopiaStore`, `getNeopiaData`, `updateStoreProducts`, … (+18) |
| 1047 | `Kacheek Class` | parent | 2 | `prepare`, `select` |
| 1048 | `Neopia Product Preview Class` | parent | 13 | `construct`, `deconstruct`, `define`, `getPicture`, `flipImage`, … (+8) |
| 1049 | `neopia Class` | parent | 2 | `construct`, `deconstruct` |

### `hh_room_park` (6 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1053 | `hubu_kiosk_3` | behavior | 0 |  |
| 1054 | `Hububar Class` | parent | 6 | `prepare`, `updateStuffdata`, `select`, `giveDrink`, `getDrinkId`, … (+1) |
| 1055 | `Hubu Interface Class` | parent | 9 | `construct`, `deconstruct`, `showBusClosed`, `hideVoteScreen`, `showVoteQuestion`, … (+4) |
| 1056 | `Hubu Handler Class` | parent | 7 | `construct`, `deconstruct`, `handle_cannot_enter_bus`, `handle_vote_question`, `handle_vote_results`, … (+2) |
| 1057 | `park_a Class` | parent | 16 | `construct`, `deconstruct`, `prepare`, `showprogram`, `handle_bus_door`, … (+11) |
| 1058 | `park_b Class` | parent | 5 | `construct`, `deconstruct`, `prepare`, `showprogram`, `busTeleport` |

### `hh_buffer` (5 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 112 | `Buffer Component Class` | parent | 86 | `construct`, `deconstruct`, `isEnabled`, `reloadDynamicFurnitureCastList`, `addDynamicFurnitureCastsFromList`, … (+81) |
| 113 | `Buffer Handler Class` | parent | 9 | `construct`, `deconstruct`, `parseActiveObject`, `handle_stuffdataupdate`, `handle_activeobject_remove`, … (+4) |
| 114 | `Furniture Placeholder Class` | parent | 3 | `prepare`, `update`, `setAnimMembersToFrame` |
| 115 | `OLD_Buffer Component Class` | parent | 12 | `construct`, `deconstruct`, `processObject`, `downloadCompleted`, `downloadObject`, … (+7) |
| 116 | `OLD_Buffer Handler Class` | parent | 9 | `construct`, `deconstruct`, `parseActiveObject`, `handle_stuffdataupdate`, `handle_activeobject_remove`, … (+4) |

### `hh_recycler` (5 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 718 | `Recycler Interface Class` | parent | 24 | `construct`, `deconstruct`, `setHostWindowObject`, `setHeaderImage`, `setViewToState`, … (+19) |
| 719 | `Recycler Component Class` | parent | 30 | `construct`, `deconstruct`, `Initialize`, `enableService`, `requestRecyclerState`, … (+25) |
| 720 | `Recycler Handler Class` | parent | 9 | `construct`, `deconstruct`, `handle_recycler_configuration`, `handle_recycler_status`, `handle_approve_recycling_result`, … (+4) |
| 721 | `Recycler Progress Animation Class` | parent | 6 | `construct`, `deconstruct`, `startAnimation`, `stopAnimation`, `getElementPosition`, … (+1) |
| 722 | `Recycler Status Icon Class` | parent | 10 | `construct`, `deconstruct`, `showRecyclerButton`, `hideRecyclerButton`, `setFlashing`, … (+5) |

### `hh_room_picnic` (5 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1059 | `picnic Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1060 | `Palm Class` | parent | 2 | `define`, `update` |
| 1061 | `Soda Case Class` | parent | 3 | `prepare`, `select`, `giveDrink` |
| 1062 | `Picnic Carrot Class` | parent | 3 | `prepare`, `select`, `giveItem` |
| 1063 | `Picnic Grill Class` | parent | 3 | `prepare`, `select`, `giveItem` |

### `hh_room_picnic_autumn` (5 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1064 | `picnic Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1065 | `Palm Class` | parent | 2 | `define`, `update` |
| 1066 | `Soda Case Class` | parent | 3 | `prepare`, `select`, `giveDrink` |
| 1067 | `Picnic Carrot Class` | parent | 3 | `prepare`, `select`, `giveItem` |
| 1068 | `Picnic Grill Class` | parent | 3 | `prepare`, `select`, `giveItem` |

### `hh_room_picnic_blossom` (5 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1069 | `picnic Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1070 | `Palm Class` | parent | 2 | `define`, `update` |
| 1071 | `Soda Case Class` | parent | 3 | `prepare`, `select`, `giveDrink` |
| 1072 | `Picnic Carrot Class` | parent | 3 | `prepare`, `select`, `giveItem` |
| 1073 | `Picnic Grill Class` | parent | 3 | `prepare`, `select`, `giveItem` |

### `hh_room_picnic_pirate` (5 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1074 | `picnic Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1075 | `Palm Class` | parent | 2 | `define`, `update` |
| 1076 | `Soda Case Class` | parent | 3 | `prepare`, `select`, `giveDrink` |
| 1077 | `Picnic Carrot Class` | parent | 3 | `prepare`, `select`, `giveItem` |
| 1078 | `Picnic Grill Class` | parent | 3 | `prepare`, `select`, `giveItem` |

### `hh_roomdimmer` (5 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1211 | `Color Converter Class` | movie | 2 | `RGBtoHSL`, `HSLtoRGB` |
| 1212 | `Roomdimmer Interface Class` | parent | 22 | `construct`, `deconstruct`, `showControlPanel`, `update`, `hide`, … (+17) |
| 1213 | `Roomdimmer Component Class` | parent | 17 | `construct`, `deconstruct`, `turnOff`, `select`, `Remove`, … (+12) |
| 1214 | `Roomdimmer Handler Class` | parent | 4 | `construct`, `deconstruct`, `handleDimmerPresets`, `regMsgList` |
| 1215 | `Furniture Roomdimmer Class` | parent | 4 | `deconstruct`, `define`, `select`, `setState` |

### `habbo` (4 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 80 | `Init` | behavior | 1 | `exitFrame` |
| 81 | `Loop` | behavior | 1 | `exitFrame` |
| 82 | `Initialization` | movie | 1 | `prepareMovie` |
| 83 | `habbo_movie_96` | movie | 0 |  |

### `habbo-xl` (4 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 84 | `Init` | behavior | 1 | `exitFrame` |
| 85 | `Loop` | behavior | 1 | `exitFrame` |
| 86 | `Initialization` | movie | 1 | `prepareMovie` |
| 87 | `habbo-xl_movie_96` | movie | 0 |  |

### `hh_dynamic_downloader` (4 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 197 | `Dynamic Downloader Component Class` | parent | 15 | `construct`, `initPersistentFurnidata`, `isAssetDownloaded`, `downloadCastDynamically`, `handleCompletedCastDownload`, … (+10) |
| 198 | `Dynamic Downloader Handler Class` | parent | 5 | `construct`, `deconstruct`, `handle_furni_revisions`, `handle_alias_list`, `regMsgList` |
| 199 | `Dynamic Download Instance` | parent | 14 | `construct`, `addCallbackListener`, `purgeCallbacks`, `setAssetId`, `getAssetId`, … (+9) |
| 200 | `Persistent Furni Data Container` | parent | 8 | `construct`, `deconstruct`, `getProps`, `getPropsByClass`, `initDownload`, … (+3) |

### `hh_farming` (4 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 242 | `Farming Interface Class` | parent | 63 | `construct`, `deconstruct`, `skillEarned`, `gardeningEarned`, `askGardeningStats`, … (+58) |
| 243 | `Farming Component Class` | parent | 28 | `construct`, `deconstruct`, `clearCrops`, `forgetCrop`, `rememberCrop`, … (+23) |
| 244 | `Farming Handler Class` | parent | 12 | `construct`, `deconstruct`, `handle_farming_tokens`, `handle_pumpkin_tokens`, `handle_mushroom_tokens`, … (+7) |
| 245 | `Farming Product Preview Class` | parent | 13 | `construct`, `deconstruct`, `define`, `getPicture`, `flipImage`, … (+8) |

### `hh_kiosk_room` (4 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 663 | `RoomKiosk Interface Class` | parent | 37 | `construct`, `deconstruct`, `showHideRoomKiosk`, `requestKioskData`, `ChangeWindowView`, … (+32) |
| 664 | `RoomKiosk Component Class` | parent | 14 | `construct`, `deconstruct`, `showHideRoomKiosk`, `sendNewRoomData`, `sendRoomModel`, … (+9) |
| 665 | `RoomKiosk Handler Class` | parent | 8 | `construct`, `deconstruct`, `handle_flatcreated`, `handle_error`, `handle_shop_exteriors`, … (+3) |
| 666 | `Roommatic Class` | parent | 2 | `select`, `useRoomKiosk` |

### `hh_club` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 159 | `Club Interface Class` | parent | 17 | `construct`, `setClubSelection`, `updateClubSelection`, `toggleClubUseWeb`, `updateClubUseWebCheckbox`, … (+12) |
| 160 | `Club Component Class` | parent | 6 | `construct`, `deconstruct`, `setStatus`, `getStatus`, `subscribe`, … (+1) |
| 161 | `Club Handler Class` | parent | 5 | `construct`, `deconstruct`, `handle_ok`, `handle_scr_sinfo`, `regMsgList` |

### `hh_entry_base` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 212 | `Entry Interface Class` | parent | 27 | `construct`, `deconstruct`, `showHotel`, `hideHotel`, `showEntryBar`, … (+22) |
| 213 | `Entry Component Class` | parent | 6 | `construct`, `deconstruct`, `enterEntry`, `leaveEntry`, `getState`, … (+1) |
| 214 | `Swap Animation Class` | parent | 7 | `construct`, `deconstruct`, `define`, `setInitDelay`, `setAnimDelay`, … (+2) |

### `hh_poll` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 709 | `Poll Interface Class` | parent | 18 | `construct`, `deconstruct`, `showOffer`, `hideOffer`, `showQuestion`, … (+13) |
| 710 | `Poll Component Class` | parent | 30 | `construct`, `deconstruct`, `getQuestionAvailable`, `getNewQuestion`, `getPollHeadLine`, … (+25) |
| 711 | `Poll Handler Class` | parent | 6 | `construct`, `deconstruct`, `handle_poll_offer`, `handle_poll_contents`, `handle_poll_error`, … (+1) |

### `hh_room_rooftop` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1115 | `rooftop Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1116 | `Rooftop Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 1117 | `rooftop_2 Class` | parent | 3 | `construct`, `deconstruct`, `update` |

### `hh_room_rooftop_hw08` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1118 | `rooftop Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1119 | `Rooftop Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 1120 | `rooftop_2 Class` | parent | 3 | `construct`, `deconstruct`, `update` |

### `hh_room_rooftop_xms08` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1121 | `rooftop Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1122 | `Rooftop Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 1123 | `rooftop_2 Class` | parent | 3 | `construct`, `deconstruct`, `update` |

### `hh_room_sunsetcafe` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1134 | `sunsetcafe Class` | movie | 20 | `construct`, `deconstruct`, `prepare`, `showprogram`, `changeDiscoStyle`, … (+15) |
| 1135 | `sunset_cafe Class` | parent | 15 | `construct`, `deconstruct`, `prepare`, `showprogram`, `changeDiscoStyle`, … (+10) |
| 1136 | `Duck Class` | parent | 4 | `define`, `setNewMoveTarget`, `enableMoving`, `update` |

### `hh_shutter_showdown` (3 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1258 | `TheSnap Interface Class` | parent | 48 | `construct`, `deconstruct`, `update`, `openOriginsSnap`, `openChallenge`, … (+43) |
| 1259 | `TheSnap Component Class` | parent | 11 | `construct`, `deconstruct`, `setParticipationPhotoID`, `setChallenge`, `getChallenge`, … (+6) |
| 1260 | `TheSnap Handler Class` | parent | 8 | `construct`, `deconstruct`, `handle_participation`, `handle_challenge`, `handle_voting`, … (+3) |

### `hh_entry_br` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 215 | `Entry Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 216 | `Entry Car Class` | parent | 3 | `define`, `reset`, `update` |

### `hh_entry_es` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 217 | `Entry Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 218 | `Entry Car Class` | parent | 3 | `define`, `reset`, `update` |

### `hh_entry_ru` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 226 | `Entry Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 227 | `Entry Car Class` | parent | 3 | `define`, `reset`, `update` |

### `hh_entry_uk` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 228 | `Entry Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 229 | `Entry Car Class` | parent | 3 | `define`, `reset`, `update` |

### `hh_entry_us` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 230 | `Entry Cloud Class` | parent | 7 | `define`, `getFirstTurnPoint`, `initCloud`, `getNextTurnPoint`, `update`, … (+2) |
| 231 | `Entry Car Class` | parent | 3 | `define`, `reset`, `update` |

### `hh_pets` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 699 | `Pet Class` | parent | 97 | `construct`, `deconstruct`, `define`, `setup`, `update`, … (+92) |
| 700 | `Petpart Class` | parent | 18 | `deconstruct`, `define`, `update`, `felt`, `render`, … (+13) |

### `hh_pets_common` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 701 | `Pet Class` | parent | 57 | `construct`, `deconstruct`, `define`, `setup`, `update`, … (+52) |
| 702 | `Petpart Class` | parent | 17 | `deconstruct`, `define`, `update`, `render`, `defineDir`, … (+12) |

### `hh_room_gamehall` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1033 | `Game Init Class` | parent | 2 | `construct`, `deconstruct` |
| 1034 | `entryhall Class` | parent | 4 | `construct`, `deconstruct`, `prepare`, `update` |

### `hh_room_hallway` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1035 | `hallway I Class` | parent | 2 | `construct`, `deconstruct` |
| 1036 | `hallway II Class` | parent | 2 | `construct`, `deconstruct` |

### `hh_room_landscapes` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1038 | `hh_room_landscapes_behavior_6` | behavior | 1 | `mouseUp` |
| 1039 | `Pseudorandom Number Generator Class` | parent | 7 | `construct`, `setSeed`, `setModulus`, `iterate`, `getScaled`, … (+2) |

### `hh_room_lobby` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1040 | `lobby_a Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1041 | `Lobby Bubble Class` | parent | 3 | `define`, `replace`, `update` |

### `hh_room_lobby_xms08` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1042 | `lobby_a Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1043 | `Lobby Bubble Class` | parent | 3 | `define`, `replace`, `update` |

### `hh_room_starlounge` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1126 | `star_lounge Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1127 | `Star Lounge Gradient Class` | parent | 4 | `define`, `update`, `makeCreases`, `cleanUp` |

### `hh_room_starlounge bug` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1128 | `star_lounge Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1129 | `Star Lounge Gradient Class` | parent | 4 | `define`, `update`, `makeCreases`, `cleanUp` |

### `hh_room_starlounge_cloudy` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1130 | `star_lounge Class` | parent | 3 | `construct`, `deconstruct`, `update` |
| 1131 | `Star Lounge Gradient Class` | parent | 4 | `define`, `update`, `makeCreases`, `cleanUp` |

### `hh_room_theater_xmas` (2 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1151 | `theater Class` | parent | 1 | `showprogram` |
| 1152 | `theater Class` | parent | 1 | `showprogram` |

### `empty` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 0 | `empty_movie_1` | movie | 0 |  |

### `hh_human_acc_chest` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 365 | `hh_human_acc_chest_movie_7` | movie | 0 |  |

### `hh_patch_br` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 698 | `Text Wrapper Patch BR` | parent | 1 | `createImgFromTxt` |

### `hh_room_bar` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1020 | `bar_b Class` | parent | 1 | `showprogram` |

### `hh_room_cinema` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1021 | `cinema_a Class` | parent | 4 | `construct`, `deconstruct`, `eventProc`, `update` |

### `hh_room_clubmammoth` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1022 | `club_mammoth Class` | movie | 20 | `construct`, `deconstruct`, `prepare`, `showprogram`, `changeDiscoStyle`, … (+15) |

### `hh_room_den` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1023 | `hh_room_den_movie_18` | movie | 0 |  |

### `hh_room_disco` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1024 | `malja_bar_b Class` | parent | 1 | `showprogram` |

### `hh_room_disco_nokia` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1025 | `malja_bar_b Class` | parent | 5 | `construct`, `deconstruct`, `prepare`, `update`, `showprogram` |

### `hh_room_floatinggarden` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1026 | `floatinggarden Class` | parent | 5 | `construct`, `deconstruct`, `prepare`, `update`, `getAnimSprites` |

### `hh_room_kitchen` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1037 | `cr_kitchen Class` | parent | 36 | `construct`, `deconstruct`, `prepare`, `kitchenStationClick`, `kitchenEventProc`, … (+31) |

### `hh_room_old_skool` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1050 | `old_skool1 Class` | parent | 10 | `construct`, `deconstruct`, `prepare`, `update`, `fullRotation`, … (+5) |

### `hh_room_orient` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1051 | `orient Class` | parent | 10 | `construct`, `deconstruct`, `prepare`, `showprogram`, `changeDiscoStyle`, … (+5) |

### `hh_room_orient_hw08` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1052 | `orient Class` | parent | 10 | `construct`, `deconstruct`, `prepare`, `showprogram`, `changeDiscoStyle`, … (+5) |

### `hh_room_space_cafe` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1124 | `space_cafe Class` | parent | 1 | `showprogram` |

### `hh_room_sport` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1125 | `Sport Drink Machine Class` | parent | 3 | `prepare`, `select`, `giveItem` |

### `hh_room_sun_terrace_xms08` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1132 | `LocZ Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |

### `hh_room_sun_xms08` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1133 | `LocZ Definer Behavior` | behavior | 3 | `print`, `getBehaviorDescription`, `getPropertyDescriptionList` |

### `hh_room_theater` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1147 | `theater Class` | parent | 1 | `showprogram` |

### `hh_room_theater_easter` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1148 | `theater Class` | parent | 1 | `showprogram` |

### `hh_room_theater_halloween` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1149 | `theater Class` | parent | 1 | `showprogram` |

### `hh_room_theater_hbowood` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1150 | `theater Class` | parent | 1 | `showprogram` |

### `hh_room_tv_studio_general` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1153 | `hh_room_tv_studio_general_movie_9` | movie | 0 |  |

### `hh_room_tv_studio_viva` (1 scripts)

| # | Script Name | Type | Handlers | Sample Handlers |
| ---: | --- | --- | ---: | --- |
| 1154 | `hh_room_tv_studio_viva_movie_9` | movie | 0 |  |
