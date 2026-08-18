package codec

func DeltaEncode(nums []uint64) []uint64 {
	if len(nums) == 0 {
		return nil
	}
	out := make([]uint64, len(nums))
	out[0] = nums[0]
	for i := 1; i < len(nums); i++ {
		if nums[i] >= nums[i-1] {
			out[i] = nums[i] - nums[i-1]
		} else {
			out[i] = nums[i]
		}
	}
	return out
}

func DeltaDecode(nums []uint64) []uint64 {
	if len(nums) == 0 {
		return nil
	}
	out := make([]uint64, len(nums))
	out[0] = nums[0]
	for i := 1; i < len(nums); i++ {
		out[i] = out[i-1] + nums[i]
	}
	return out
}
