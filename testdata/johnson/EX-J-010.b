main() {

    printf("%d",min(2,3)*10+min(5,1));
}
min(a,b) { auto x; if( a<b ) x=a;
else x=b; return(x); }
