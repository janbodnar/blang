main() {
    auto a,b; a=2; b=3; flip(&a,&b);
    printf("%d",10*a+b);
}
flip(x,y){
   auto t;
    t = *y;
    *x = *y;
    *y = t;
    }
