#ifndef TRIE_H
#define TRIE_H

#include <stdbool.h>

#define ALPHABET_SIZE 26

typedef struct TrieNode {
    struct TrieNode *children[ALPHABET_SIZE];
    bool isEndOfWord;
} TrieNode;

TrieNode* createNode(void);

void insert(TrieNode *root, const char *word);

bool search(TrieNode *root, const char *word);

bool startsWith(TrieNode *root, const char *prefix);


bool deleteWord(TrieNode *root, const char *word, int depth);

void freeTrie(TrieNode *root);

#endif /* TRIE_H */
