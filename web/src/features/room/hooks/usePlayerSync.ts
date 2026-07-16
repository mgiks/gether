import { useEffect, useRef } from "react";
import { PlayState, type Player } from "../types/player";
import type { RoomState } from "../reducers/roomStateReducer";

export function usePlayerSync(player: Player, roomState: RoomState, userRole: string) {
  if (userRole === "owner") {
    return
  }

  const startedPlayingAtInMillisecondsRef = useRef<DOMHighResTimeStamp>(-1)

  useEffect(() => {
    let intervalId = -1

    const synchState = async () => {
      const state = roomState.playerState

      switch (state.playState) {
        case PlayState.PLAYING:
          startedPlayingAtInMillisecondsRef.current = performance.now()
          player.playVideo()
          player.seekTo(state.secondsElapsed)
          break

        case PlayState.PAUSED:
          startedPlayingAtInMillisecondsRef.current = -1
          player.pauseVideo()
          player.seekTo(state.secondsElapsed)
          break

        case PlayState.ENDED:
          startedPlayingAtInMillisecondsRef.current = -1
          player.stopVideo()
          break;

        default:
          break
      }

      if (state.playState !== PlayState.UNSTARTED) {
        await player.seekTo(state.secondsElapsed)
      }

      intervalId = setInterval(async () => {
        if (state.playState !== (await player.getPlayState())) {
          switch (state.playState) {
            case PlayState.PLAYING:
              player.playVideo()
              break
            case PlayState.UNSTARTED:
            case PlayState.PAUSED:
              player.pauseVideo()
              break
            case PlayState.ENDED:
              player.stopVideo()
              break;
            default:
              player.pauseVideo()
              break;
          }
        }

        let secondsElapsed = state.secondsElapsed

        if (state.playState === PlayState.PLAYING) {
          const startedPlayingAtInSeconds = (startedPlayingAtInMillisecondsRef.current / 1000)
          const currentlyPlayingAtInSeconds = (performance.now() / 1000)

          secondsElapsed = secondsElapsed + (currentlyPlayingAtInSeconds - startedPlayingAtInSeconds)
        }

        if (secondsElapsed === -1) {
          return
        }

        if (state.playState !== PlayState.ENDED) {
          const timeDiffInSeconds = Math.abs(secondsElapsed - (await player.getCurrentSecondsElapsed()))
          if (timeDiffInSeconds > 0.3) {
            player.seekTo(secondsElapsed)
          }
        } else {
          player.stopVideo()
        }
      }, 1000)
    }

    synchState()

    return () => {
      clearInterval(intervalId)
    }
  }, [roomState.playerState])
}
