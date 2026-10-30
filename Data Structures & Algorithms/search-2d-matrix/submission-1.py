class Solution:
    def searchMatrix(self, matrix: List[List[int]], target: int) -> bool:
        w, h = len(matrix[0]), len(matrix)
        l, r = 0, w * h
        while l < r:
            mid = l + (r - l) // 2
            i, j = mid % w, mid // w
            # print('(i, j)', i, j, matrix[j][i], 'mid:', mid, 'w:', w, 'h:', h)
            if matrix[j][i] == target:
                return True
            elif matrix[j][i] < target:
                l = mid + 1
            else:
                r = mid
        return False

        