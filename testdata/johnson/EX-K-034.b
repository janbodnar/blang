main() {
    auto x,y; y=511; x = ~y&0777; printf("%d ",x); y=15; x = ~y&0777;
    printf("%d",x);
}
