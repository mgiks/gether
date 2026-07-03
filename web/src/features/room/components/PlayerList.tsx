export type PlayerListProps = {
  userName: string
  ownerName: string
  viewerNames: string[]
}

function PlayerList({ userName, ownerName, viewerNames }: PlayerListProps) {
  return (
    <div>
      {sortNames(userName, ownerName, [...viewerNames, ownerName]).map((name, i) => (
        <div key={i}>
          {name === ownerName ? name + " - owner" : name}
        </div>
      ))}
    </div>
  )
}

function sortNames(userName: string, ownerName: string, userNames: string[]) {
  return userNames.toSorted((a, b) => {
    const rank = (name: string) => {
      if (name === userName) return 0
      if (name === ownerName) return 1
      return 2
    }

    return rank(a) - rank(b)
  })
}

export default PlayerList
