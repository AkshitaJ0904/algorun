#!/bin/bash

echo "📦 Adding 10 New Problems to AlgoRun"
echo "===================================="
echo ""

cd "$(dirname "$0")"

# Create problems directory if it doesn't exist
mkdir -p problems

# Count existing problems
EXISTING=$(ls problems/*.json 2>/dev/null | wc -l | tr -d ' ')
echo "📊 Current problems: $EXISTING"
echo ""

# Problem 1: Palindrome Number
cat > problems/palindrome-number.json << 'EOF'
{
  "id": "palindrome-number",
  "title": "Palindrome Number",
  "description": "Given an integer x, return true if x is a palindrome, and false otherwise.\n\nAn integer is a palindrome when it reads the same backward as forward.\n\nFor example, 121 is a palindrome while 123 is not.",
  "constraints": "-2^31 <= x <= 2^31 - 1",
  "input_format": "A single integer x",
  "output_format": "true or false",
  "samples": [
    {
      "input": "121",
      "output": "true"
    },
    {
      "input": "-121",
      "output": "false"
    },
    {
      "input": "10",
      "output": "false"
    }
  ],
  "generator_config": {
    "min_n": -1000000,
    "max_n": 1000000
  }
}
EOF
echo "✅ Added: Palindrome Number"

# Problem 2: Valid Parentheses
cat > problems/valid-parentheses.json << 'EOF'
{
  "id": "valid-parentheses",
  "title": "Valid Parentheses",
  "description": "Given a string s containing just the characters '(', ')', '{', '}', '[' and ']', determine if the input string is valid.\n\nAn input string is valid if:\n1. Open brackets must be closed by the same type of brackets.\n2. Open brackets must be closed in the correct order.\n3. Every close bracket has a corresponding open bracket of the same type.",
  "constraints": "1 <= s.length <= 10^4\ns consists of parentheses only '()[]{}',",
  "input_format": "A single string containing parentheses",
  "output_format": "true or false",
  "samples": [
    {
      "input": "()",
      "output": "true"
    },
    {
      "input": "()[]{}",
      "output": "true"
    },
    {
      "input": "(]",
      "output": "false"
    }
  ],
  "generator_config": {
    "min_length": 1,
    "max_length": 100
  }
}
EOF
echo "✅ Added: Valid Parentheses"

# Problem 3: Maximum Subarray
cat > problems/maximum-subarray.json << 'EOF'
{
  "id": "maximum-subarray",
  "title": "Maximum Subarray",
  "description": "Given an integer array nums, find the subarray with the largest sum, and return its sum.\n\nA subarray is a contiguous part of an array.",
  "constraints": "1 <= nums.length <= 10^5\n-10^4 <= nums[i] <= 10^4",
  "input_format": "An array of integers in the format [num1,num2,...]",
  "output_format": "A single integer representing the maximum sum",
  "samples": [
    {
      "input": "[-2,1,-3,4,-1,2,1,-5,4]",
      "output": "6"
    },
    {
      "input": "[1]",
      "output": "1"
    },
    {
      "input": "[5,4,-1,7,8]",
      "output": "23"
    }
  ],
  "generator_config": {
    "min_n": 1,
    "max_n": 100,
    "min_value": -100,
    "max_value": 100
  }
}
EOF
echo "✅ Added: Maximum Subarray"

# Problem 4: Merge Sorted Arrays
cat > problems/merge-sorted-arrays.json << 'EOF'
{
  "id": "merge-sorted-arrays",
  "title": "Merge Two Sorted Arrays",
  "description": "You are given two integer arrays nums1 and nums2, sorted in non-decreasing order.\n\nMerge nums1 and nums2 into a single array sorted in non-decreasing order.\n\nReturn the merged array.",
  "constraints": "0 <= nums1.length, nums2.length <= 200\n-10^9 <= nums1[i], nums2[i] <= 10^9",
  "input_format": "Two lines:\nFirst line: array nums1 in format [num1,num2,...]\nSecond line: array nums2 in format [num1,num2,...]",
  "output_format": "A single array containing all elements sorted",
  "samples": [
    {
      "input": "[1,2,3]\n[2,5,6]",
      "output": "[1,2,2,3,5,6]"
    },
    {
      "input": "[1]\n[]",
      "output": "[1]"
    },
    {
      "input": "[]\n[1]",
      "output": "[1]"
    }
  ],
  "generator_config": {
    "min_n": 0,
    "max_n": 50,
    "min_value": -1000,
    "max_value": 1000
  }
}
EOF
echo "✅ Added: Merge Two Sorted Arrays"

# Problem 5: Binary Search
cat > problems/binary-search.json << 'EOF'
{
  "id": "binary-search",
  "title": "Binary Search",
  "description": "Given an array of integers nums which is sorted in ascending order, and an integer target, write a function to search target in nums.\n\nIf target exists, then return its index. Otherwise, return -1.\n\nYou must write an algorithm with O(log n) runtime complexity.",
  "constraints": "1 <= nums.length <= 10^4\n-10^4 < nums[i], target < 10^4\nAll integers in nums are unique\nnums is sorted in ascending order",
  "input_format": "Two lines:\nFirst line: sorted array nums\nSecond line: target integer",
  "output_format": "Index of target, or -1 if not found",
  "samples": [
    {
      "input": "[-1,0,3,5,9,12]\n9",
      "output": "4"
    },
    {
      "input": "[-1,0,3,5,9,12]\n2",
      "output": "-1"
    }
  ],
  "generator_config": {
    "min_n": 1,
    "max_n": 100,
    "min_value": -1000,
    "max_value": 1000
  }
}
EOF
echo "✅ Added: Binary Search"

# Problem 6: Climbing Stairs
cat > problems/climbing-stairs.json << 'EOF'
{
  "id": "climbing-stairs",
  "title": "Climbing Stairs",
  "description": "You are climbing a staircase. It takes n steps to reach the top.\n\nEach time you can either climb 1 or 2 steps. In how many distinct ways can you climb to the top?",
  "constraints": "1 <= n <= 45",
  "input_format": "A single integer n",
  "output_format": "Number of distinct ways to climb",
  "samples": [
    {
      "input": "2",
      "output": "2"
    },
    {
      "input": "3",
      "output": "3"
    },
    {
      "input": "5",
      "output": "8"
    }
  ],
  "generator_config": {
    "min_n": 1,
    "max_n": 45
  }
}
EOF
echo "✅ Added: Climbing Stairs"

# Problem 7: Best Time to Buy Stock
cat > problems/best-time-buy-stock.json << 'EOF'
{
  "id": "best-time-buy-stock",
  "title": "Best Time to Buy and Sell Stock",
  "description": "You are given an array prices where prices[i] is the price of a given stock on the ith day.\n\nYou want to maximize your profit by choosing a single day to buy one stock and choosing a different day in the future to sell that stock.\n\nReturn the maximum profit you can achieve from this transaction. If you cannot achieve any profit, return 0.",
  "constraints": "1 <= prices.length <= 10^5\n0 <= prices[i] <= 10^4",
  "input_format": "An array of integers representing stock prices",
  "output_format": "Maximum profit as an integer",
  "samples": [
    {
      "input": "[7,1,5,3,6,4]",
      "output": "5"
    },
    {
      "input": "[7,6,4,3,1]",
      "output": "0"
    }
  ],
  "generator_config": {
    "min_n": 1,
    "max_n": 100,
    "min_value": 0,
    "max_value": 1000
  }
}
EOF
echo "✅ Added: Best Time to Buy and Sell Stock"

# Problem 8: Contains Duplicate
cat > problems/contains-duplicate.json << 'EOF'
{
  "id": "contains-duplicate",
  "title": "Contains Duplicate",
  "description": "Given an integer array nums, return true if any value appears at least twice in the array, and return false if every element is distinct.",
  "constraints": "1 <= nums.length <= 10^5\n-10^9 <= nums[i] <= 10^9",
  "input_format": "An array of integers",
  "output_format": "true or false",
  "samples": [
    {
      "input": "[1,2,3,1]",
      "output": "true"
    },
    {
      "input": "[1,2,3,4]",
      "output": "false"
    },
    {
      "input": "[1,1,1,3,3,4,3,2,4,2]",
      "output": "true"
    }
  ],
  "generator_config": {
    "min_n": 1,
    "max_n": 100,
    "min_value": -1000,
    "max_value": 1000
  }
}
EOF
echo "✅ Added: Contains Duplicate"

# Problem 9: Fibonacci Number
cat > problems/fibonacci-number.json << 'EOF'
{
  "id": "fibonacci-number",
  "title": "Fibonacci Number",
  "description": "The Fibonacci numbers, commonly denoted F(n) form a sequence, called the Fibonacci sequence, such that each number is the sum of the two preceding ones, starting from 0 and 1.\n\nGiven n, calculate F(n).",
  "constraints": "0 <= n <= 30",
  "input_format": "A single integer n",
  "output_format": "The nth Fibonacci number",
  "samples": [
    {
      "input": "2",
      "output": "1"
    },
    {
      "input": "3",
      "output": "2"
    },
    {
      "input": "4",
      "output": "3"
    }
  ],
  "generator_config": {
    "min_n": 0,
    "max_n": 30
  }
}
EOF
echo "✅ Added: Fibonacci Number"

# Problem 10: Single Number
cat > problems/single-number.json << 'EOF'
{
  "id": "single-number",
  "title": "Single Number",
  "description": "Given a non-empty array of integers nums, every element appears twice except for one. Find that single one.\n\nYou must implement a solution with a linear runtime complexity and use only constant extra space.",
  "constraints": "1 <= nums.length <= 3 * 10^4\n-3 * 10^4 <= nums[i] <= 3 * 10^4\nEach element in the array appears twice except for one element which appears only once.",
  "input_format": "An array of integers",
  "output_format": "The single number that appears only once",
  "samples": [
    {
      "input": "[2,2,1]",
      "output": "1"
    },
    {
      "input": "[4,1,2,1,2]",
      "output": "4"
    },
    {
      "input": "[1]",
      "output": "1"
    }
  ],
  "generator_config": {
    "min_n": 1,
    "max_n": 50,
    "min_value": -100,
    "max_value": 100
  }
}
EOF
echo "✅ Added: Single Number"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✨ Successfully added 10 new problems!"
echo ""

# Count total problems
TOTAL=$(ls problems/*.json 2>/dev/null | wc -l | tr -d ' ')
echo "📊 Total problems: $TOTAL"
echo ""

echo "Problem list:"
ls -1 problems/*.json | sed 's|problems/||' | sed 's|.json||' | nl
echo ""

echo "🚀 Next steps:"
echo "   1. Rebuild the server: go build -o bin/server ./cmd/server"
echo "   2. Restart: ./bin/server"
echo "   3. Refresh browser: http://localhost:8080"
echo ""
echo "You should now see 12 problems in the dropdown! 🎉"