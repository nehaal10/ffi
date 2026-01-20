// mylib.c - Sample C library
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// Simple math operation
int add_numbers(int a, int b) {
    return a + b;
}

// String processing
char* process_string(const char* input) {
    size_t len = strlen(input);
    char* result = (char*)malloc(len + 20);
    sprintf(result, "Processed: %s", input);
    return result;
}

// Performance-critical function
long long compute_intensive(int iterations) {
    long long sum = 0;
    for (int i = 0; i < iterations; i++) {
        sum += i * i;
    }
    return sum;
}

// Array processing
void process_array(int* arr, int size) {
    for (int i = 0; i < size; i++) {
        arr[i] = arr[i] * 2;
    }
}

// Cleanup function
void free_string(char* str) {
    free(str);
}