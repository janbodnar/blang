main() {
    extrn printf;
    auto x,y;
    if(x=1) y=2; if(!x) y=3; printf("%d ",y);
    if(x=0) y=2; if(!x) y=3;
    printf("%d",y);
}
