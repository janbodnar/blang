main() {
    extrn printf;
    auto i;
    x: if(i<3) { i++; goto x; }
    printf("%d",i);
}
