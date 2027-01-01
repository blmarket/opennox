package opennox

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type soloSession struct {
	Slot      string
	Character string
	Fresh     bool `json:",omitempty"`
}

var soloStart soloSession

func (s soloSession) active() bool { return s.Slot != "" || s.Character != "" }

func (s soloSession) path() string {
	if s.Slot != "" {
		return datapath.Save(s.Slot, common.PlayerFile)
	}
	return datapath.Save(s.Character)
}

func (s soloSession) validateName() error {
	name := s.Slot
	if s.Character != "" {
		if name != "" || !strings.EqualFold(filepath.Ext(s.Character), ".plr") {
			return fmt.Errorf("invalid solo quest character %q", s.Character)
		}
		name = s.Character
	}
	if !filepath.IsLocal(name) || name == "." || strings.ContainsAny(name, "/\\:") || (strings.EqualFold(name, common.SaveTmp) && !s.Fresh) {
		return fmt.Errorf("invalid save name %q", name)
	}
	return nil
}

func (s soloSession) validate() error {
	if err := s.validateName(); err != nil {
		return err
	}
	if st, err := ifs.Stat(s.path()); err != nil {
		return err
	} else if !st.Mode().IsRegular() || len(s.path()) >= 1024 {
		return fmt.Errorf("invalid player file %q", s.path())
	}
	return nil
}

func startSavedSession(start soloSession) error {
	replayLog.Printf("starting saved session from %q", start.path())
	noxServer.Announce = false
	quest := start.Character != ""
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	noxflags.UnsetEngine(noxflags.EngineGodMode)
	sub4D6F40(quest)
	legacy.Sub_461440(0)
	legacy.Sub_4D6F80(0)
	if quest {
		legacy.Set_nox_game_createOrJoin_815048(1)
		noxflags.SetEngine(noxflags.EngineAdmin)
		noxflags.SetGame(noxflags.GameOnline | noxflags.GameNotQuest)
		noxflags.UnsetGame(noxflags.GameModeCoop)
		sub_4D6F90(1)
		noxServer.nox_game_setQuestStage_4E3CD0(0)
		legacy.Sub_4D7440(0)
		noxServer.nox_xxx_setQuest_4D6F60(1)
		legacy.Nox_xxx_cliShowHideTubes_470AA0(1)
		legacy.Nox_xxx_cliSetMinimapZoom_472520(2300)
		legacy.Sub_43AF50()
	} else {
		noxflags.SetGame(noxflags.GameModeCoop)
		noxflags.UnsetGame(noxflags.GameOnline | noxflags.GameNotQuest)
		noxflags.UnsetEngine(noxflags.EngineAdmin)
		noxServer.ai.nox_xxx_gameSetAudioFadeoutMb(0)
		sub_4D6F90(0)
		noxServer.nox_xxx_setQuest_4D6F60(0)
		legacy.Nox_xxx_cliShowHideTubes_470AA0(0)
		legacy.Nox_xxx_cliSetMinimapZoom_472520(1110)
		legacy.Sub_4A7A70(1)
		legacy.Sub_4602F0()
	}
	if nox_xxx_parseGamedataBinPre_4D1630() == 0 {
		return fmt.Errorf("failed to load game data")
	}
	var save server.SaveGameInfo
	if legacy.Sub_41A000(start.path(), &save) == 0 || (save.Flags&4 != 0) != quest {
		return fmt.Errorf("cannot load %q for this game mode (flags %#x)", start.path(), save.Flags)
	}
	if !quest && !start.Fresh {
		if err := copySaveDir(start.Slot, common.SaveTmp); err != nil {
			return err
		}
	}
	if start.Fresh {
		// The character creation screen writes the player file before
		// hosting, but there is no saved map to load yet.
		save.Field1276 = 1
		*clientCurSave() = save
	} else {
		selectSavedPlayer(save)
	}
	if quest {
		nox_xxx_serverHost_43B4D0()
	} else {
		nox_client_guiXxxDestroy_4A24A0()
	}
	return nil
}
