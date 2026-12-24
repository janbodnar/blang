main() {
    auto v; v=getvec(5); printf("%d ",v[5]);
    v[5]=12; printf("%d %d",v[5],rlsevec(v,5));
}
