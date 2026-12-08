type Elem struct {
	value     string
	timestamp int
}
type TimeMap struct {
	m map[string][]*Elem
}

func Constructor() TimeMap {
	return TimeMap{
		m: make(map[string][]*Elem),
	}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	this.m[key] = append(this.m[key], &Elem{
		value:     value,
		timestamp: timestamp,
	})
}

func (this *TimeMap) Get(key string, timestamp int) string {
	val := ""
	if elems, exist := this.m[key]; exist {
		begin, end := 0, len(elems)-1
		for begin <= end {
			middle := (begin + end) / 2
			switch {
			case elems[middle].timestamp < timestamp:
				val = elems[middle].value
				begin = middle + 1
			case elems[middle].timestamp > timestamp:
				end = middle - 1
			default:
				return elems[middle].value
			}
		}
	}
	return val
}