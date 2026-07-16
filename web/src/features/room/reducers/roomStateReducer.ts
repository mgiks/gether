import { PlayState } from "../types/player"
import type { User } from "../types/user"

export type PlayerState = {
  videoId: string,
  playState: PlayState
  secondsElapsed: number
}

export type RoomState = {
  playerState: PlayerState
  users: User[]
}

export type RoomStateAction =
  | {
    type: "VIDEO_SET"
    videoId: string
  }
  | {
    type: "VIDEO_PLAYED"
    secondsElapsed: number
  }
  | {
    type: "VIDEO_PAUSED"
    secondsElapsed: number
  }
  | {
    type: "VIDEO_ENDED"
    secondsElapsed: number
  }
  | {
    type: "VIDEO_SEEKED"
    secondToSeekTo: number
  }
  | {
    type: "USERS_UPDATED"
    users: User[]
  }
  | {
    type: "INCREMENT_SECONDS_ELAPSED"
    incrementBy: number
  }
  | {
    type: "UPDATE_PLAYER_STATE"
    videoId: string
    playState: PlayState
    secondsElapsed: number
  }


export function roomStateReducer(state: RoomState, action: RoomStateAction): RoomState {
  switch (action.type) {
    case "VIDEO_SET":
      return {
        ...state,
        playerState: {
          ...state.playerState,
          videoId: action.videoId
        }
      }

    case "VIDEO_PLAYED":
      return {
        ...state,
        playerState: {
          ...state.playerState,
          playState: PlayState.PLAYING,
          secondsElapsed: action.secondsElapsed,
        }
      }

    case "VIDEO_PAUSED":
      return {
        ...state,
        playerState: {
          ...state.playerState,
          playState: PlayState.PAUSED,
          secondsElapsed: action.secondsElapsed,
        }
      }

    case "VIDEO_ENDED":
      return {
        ...state,
        playerState: {
          ...state.playerState,
          playState: PlayState.ENDED,
          secondsElapsed: action.secondsElapsed,
        }
      }

    case "VIDEO_SEEKED":
      return {
        ...state,
        playerState: {
          ...state.playerState,
          secondsElapsed: action.secondToSeekTo
        }
      }

    case "USERS_UPDATED":
      return {
        ...state,
        users: action.users,
      }

    case "INCREMENT_SECONDS_ELAPSED":
      return {
        ...state,
        playerState: {
          ...state.playerState,
          secondsElapsed: state.playerState.secondsElapsed + action.incrementBy,
        }
      }

    case "UPDATE_PLAYER_STATE":
      return {
        ...state,
        playerState: {
          ...state.playerState,
          secondsElapsed: action.secondsElapsed,
          videoId: action.videoId,
          playState: action.playState
        }
      }

    default:
      return state
  }
}

export const exampleVideoId = "jNQXAC9IVRw"

export const initialRoomState: RoomState = {
  playerState: {
    videoId: exampleVideoId,
    secondsElapsed: 0,
    playState: PlayState.UNSTARTED,
  },
  users: [],
}
