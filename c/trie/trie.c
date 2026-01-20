#include <stdio.h>
#include <stdlib.h>
#include <stdbool.h>
#include <string.h>

#define ALPHABET_SIZE 26

typedef struct TrieNode {
    struct TrieNode *children[ALPHABET_SIZE];
    bool isEndOfWord;
} TrieNode;

TrieNode* createNode() {
    TrieNode *node = (TrieNode *)malloc(sizeof(TrieNode));
    if (!node) {
        perror("Failed to allocate TrieNode");
        exit(EXIT_FAILURE);
    }

    node->isEndOfWord = false;
    for (int i = 0; i < ALPHABET_SIZE; i++)
        node->children[i] = NULL;

    return node;
}

void insert(TrieNode *root, const char *word) {
    TrieNode *curr = root;

    for (int i = 0; word[i] != '\0'; i++) {
        int index = word[i] - 'a';

        if (index < 0 || index >= ALPHABET_SIZE)
            continue; // ignore invalid characters

        if (!curr->children[index])
            curr->children[index] = createNode();

        curr = curr->children[index];
    }
    curr->isEndOfWord = true;
}


bool search(TrieNode *root, const char *word) {
    TrieNode *curr = root;

    for (int i = 0; word[i] != '\0'; i++) {
        int index = word[i] - 'a';
        if (index < 0 || index >= ALPHABET_SIZE)
            return false;

        if (!curr->children[index])
            return false;

        curr = curr->children[index];
    }
    return curr->isEndOfWord;
}

bool startsWith(TrieNode *root, const char *prefix) {
    TrieNode *curr = root;

    for (int i = 0; prefix[i] != '\0'; i++) {
        int index = prefix[i] - 'a';
        if (index < 0 || index >= ALPHABET_SIZE)
            return false;

        if (!curr->children[index])
            return false;

        curr = curr->children[index];
    }
    return true;
}

bool hasChildren(TrieNode *node) {
    for (int i = 0; i < ALPHABET_SIZE; i++)
        if (node->children[i])
            return true;
    return false;
}

bool deleteWord(TrieNode *node, const char *word, int depth) {
    if (!node)
        return false;

    if (word[depth] == '\0') {
        if (!node->isEndOfWord)
            return false;

        node->isEndOfWord = false;
        return !hasChildren(node);
    }

    int index = word[depth] - 'a';
    if (index < 0 || index >= ALPHABET_SIZE || !node->children[index])
        return false;

    bool shouldDeleteChild = deleteWord(node->children[index], word, depth + 1);

    if (shouldDeleteChild) {
        free(node->children[index]);
        node->children[index] = NULL;
        return !node->isEndOfWord && !hasChildren(node);
    }

    return false;
}
