#include <stdio.h>
#include <unistd.h>


int func1(int a) {
    if (a > 80) {
        return *(int *)(0x41414141);
    }
    return a + 1;
}

int func2(int b) {
    if (b == 200) {
        return *(int *)(0x41414141);
    }
}

int main() {
    char buffer[10];
    read(0, buffer, 10);

    func1(buffer[0]);
    func2(buffer[1]);
    return 0;
}