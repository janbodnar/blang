main() {
    printf("%d %d %d", test(1),test(2),test(3));
}

test(i) {
    auto j,x,xy,sum;
    while (i--) {
        j=pick(i);
        switch (j) {
        case 1:
            x=5;
            break;
        case 2:
        case 3:
            x=g(j);
        }
    labl:
        if (j<0) {
            xy=3;
            break;
        }
        xy=j/2;
    more:
        sum=+x;
    }
    return(10*sum+xy);
}

pick(i) return(i==2 ? -1 : i+1);
g(j) return(j+10);
