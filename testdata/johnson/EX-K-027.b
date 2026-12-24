main() {
    printf("%d %d %d %d",check(1),check(2),check(3),check(4));
}
check(n) { auto x; if(n==1) { x=1; } else if(n==2) { x=2; } else if(n==3) { x=3; } return(x); }
