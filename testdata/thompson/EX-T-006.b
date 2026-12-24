main() {
    extrn printf;
    auto x;
    x=7;
    printf("%d",*(&x));
}
