/** 
 * Forward declaration of guess API.
 * @param  num   your guess
 * @return 	     -1 if num is higher than the picked number
 *			      1 if num is lower than the picked number
 *               otherwise return 0
 * func guess(num int) int;
 */

func guessNumber(n int) int {
	begin, end := 0, n
	for begin <= end {
		middle := (begin + end) / 2
		switch guess(middle){
		case -1:
			end = middle - 1
		case 1:
			begin = middle + 1
		default:
			return middle
		}
	}
	return -1
}
