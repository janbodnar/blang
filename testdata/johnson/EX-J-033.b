main() {

    printf("%d",min(1,2)*100+min(2,2)*10+min(3,2));
}
min(a,b) {
    if( a<b ) return(a);
    else return(b);
    }
