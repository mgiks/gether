import { adjectives, animals, colors, uniqueNamesGenerator } from "unique-names-generator";

export function getRandomUserName() {
  return uniqueNamesGenerator({
    dictionaries: [adjectives, colors, animals],
    separator: "",
    style: "capital",
    length: 2,
  });
}
