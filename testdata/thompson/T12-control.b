main() {
    extrn putchar;
    auto p; p=start; goto p;
    putchar('X');
start:
    switch 1 { case 1: putchar('A'); case 2: putchar('B'); }
    switch (1) { case 1: putchar('C'); case 2: putchar('D'); }
}
