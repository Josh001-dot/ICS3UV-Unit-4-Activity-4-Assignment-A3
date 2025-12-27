/**
 * @author Joshua Adeyemi
 * @version 1.0.0
 * @date 2025-12-26
 * @fileoverview Word search using predefined functions.
 */

const sentence: string = prompt("Please enter a sentence?") || "";
const searchWord: string = prompt("Please enter a word to search for in your sentence?") || "";

if (sentence.includes(searchWord)) {
  console.log(`Hooray, the word ${searchWord} was found in the sentence: ${sentence}`);
} else {
  console.log(`Sorry, the word ${searchWord} was not found in the sentence: ${sentence}`);
}

console.log("\nDone.");
