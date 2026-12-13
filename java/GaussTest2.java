public class GaussTest2 {
    private static int add(int a, int b) {
        return a + b;
    }

    public static void main(String[] args) {
        int sum = 0;
        for (int i = 1; i <= 100; i++) {
            sum = add(sum, i);
        }
        System.out.println(sum);
    }
}
